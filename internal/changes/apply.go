package changes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"willem/internal/audio"
	"willem/internal/library"
)

const UndoQuota = int64(5_000_000_000)

var ErrUndoQuota = errors.New("this batch exceeds the retained undo quota")
var ErrConflict = errors.New("file operation conflicts with external changes")

type JournalExtra struct {
	PublishedHash   string
	UndoStamp       library.FileStamp
	UndoSourceStamp library.FileStamp
}
type Record struct {
	Extra          JournalExtra      `json:"-"`
	Item           Item              `json:"item"`
	Stage          string            `json:"stage"`
	ErrorCode      string            `json:"errorCode,omitempty"`
	ErrorMessage   string            `json:"errorMessage,omitempty"`
	SnapshotName   string            `json:"-"`
	SnapshotBytes  int64             `json:"-"`
	TempName       string            `json:"-"`
	PublishedStamp library.FileStamp `json:"-"`
}

type Journal interface {
	Records(context.Context, string, string, int) ([]Record, error)
	UpdateRecord(context.Context, string, Record) error
	FinishRecord(context.Context, string, Record, library.Track) error
	ReserveUndo(context.Context, string, int64) ([]string, error)
	WriteCancelled(context.Context, string) (bool, error)
	FinishBatch(context.Context, string) error
	ActiveBatches(context.Context) ([]string, error)
	BeginUndo(context.Context, string) error
	FinishUndo(context.Context, string, string) error
	FinishUndoRecord(context.Context, string, Record, library.Track) error
	ActiveUndos(context.Context) ([]string, error)
}

type Engine struct {
	Roots     library.Roots
	Store     Journal
	Covers    audio.CoverStore
	UndoQuota int64
	AfterStep func(string) error
}

func (e *Engine) step(stage string) error {
	if e.AfterStep != nil {
		return e.AfterStep(stage)
	}
	return nil
}

func (e *Engine) Apply(ctx context.Context, job string) error {
	quota := e.UndoQuota
	if quota <= 0 {
		quota = UndoQuota
	}
	if err := e.preflight(ctx, job); err != nil {
		return err
	}
	pruned, err := e.Store.ReserveUndo(ctx, job, quota)
	if err != nil {
		if errors.Is(err, ErrUndoQuota) {
			_ = e.eachRecord(ctx, job, func(record Record) error {
				if record.Stage != "reserved" {
					return nil
				}
				e.removeSnapshot(record.SnapshotName)
				record.SnapshotName, record.SnapshotBytes = "", 0
				return e.fail(ctx, job, record, "UNDO_QUOTA", "The batch exceeds the retained undo quota.")
			})
			_ = e.Store.FinishBatch(ctx, job)
		}
		return err
	}
	for _, name := range pruned {
		e.removeSnapshot(name)
	}
	if err = e.step("reserved"); err != nil {
		return err
	}
	return e.eachRecord(ctx, job, func(record Record) error {
		if record.Stage == "applied" || record.Stage == "failed" || record.Stage == "skipped" {
			return nil
		}
		stop, err := e.Store.WriteCancelled(ctx, job)
		if err != nil {
			return err
		}
		if stop && record.Stage != "published" && record.Stage != "staged" {
			record.Stage = "skipped"
			return e.Store.UpdateRecord(ctx, job, record)
		}
		return e.applyOne(ctx, job, record)
	})
}

func (e *Engine) Recover(ctx context.Context) error {
	undos, err := e.Store.ActiveUndos(ctx)
	if err != nil {
		return err
	}
	for _, id := range undos {
		if err = e.Undo(ctx, id); err != nil && !errors.Is(err, ErrConflict) {
			return err
		}
	}
	batches, err := e.Store.ActiveBatches(ctx)
	if err != nil {
		return err
	}
	for _, id := range batches {
		if err = e.Apply(ctx, id); err != nil {
			return err
		}
		if err = e.Store.FinishBatch(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) eachRecord(ctx context.Context, job string, visit func(Record) error) error {
	var after string
	for {
		records, err := e.Store.Records(ctx, job, after, 1)
		if err != nil {
			return err
		}
		if len(records) == 0 {
			return nil
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if err = visit(records[0]); err != nil {
			return err
		}
		after = records[0].Item.ID
	}
}

func (e *Engine) preflight(ctx context.Context, job string) error {
	return e.eachRecord(ctx, job, func(record Record) error {
		if record.Stage != "planned" {
			return nil
		}
		file, err := e.openExpected(record.Item.Before, record.Item.Stamp)
		if err != nil {
			return e.fail(ctx, job, record, "FILE_CHANGED", "The source file changed before the write.")
		}
		defer file.Close()
		snapshot, err := audio.ReadSnapshot(ctx, file)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return e.fail(ctx, job, record, "SNAPSHOT_FAILED", "Could not save the original metadata.")
		}
		name := job + "-" + record.Item.ID + ".json"
		size, err := e.saveSnapshot(name, snapshot)
		if err != nil {
			return err
		}
		record.SnapshotName, record.SnapshotBytes, record.Stage = name, size, "reserved"
		return e.Store.UpdateRecord(ctx, job, record)
	})
}

func (e *Engine) openExpected(track library.Track, stamp library.FileStamp) (*os.File, error) {
	track.Stamp = stamp
	return library.OpenAudio(e.Roots, track)
}

func (e *Engine) applyOne(ctx context.Context, job string, record Record) error {
	from, err := e.openRoot(record.Item.Before.Root)
	if err != nil {
		return err
	}
	defer from.Close()
	to, err := e.openRoot(record.Item.After.Root)
	if err != nil {
		return err
	}
	defer to.Close()
	if record.Stage == "reserved" {
		source, err := e.openExpected(record.Item.Before, record.Item.Stamp)
		if err != nil {
			return e.fail(ctx, job, record, "FILE_CHANGED", "The source file changed before the write.")
		}
		defer source.Close()
		tempName := ".willem-" + job + "-" + record.Item.ID + filepath.Ext(record.Item.Before.RelativePath)
		_ = to.Remove(tempName)
		temp, err := to.OpenFile(tempName, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
		if err != nil {
			return e.writeFailure(ctx, job, record, err)
		}
		defer temp.Close()
		info, err := source.Stat()
		if err == nil {
			err = temp.Chmod(info.Mode().Perm())
		}
		edit := record.Item.Edit
		if err == nil && edit.CoverID != nil && *edit.CoverID != "" {
			var cover audio.Artwork
			cover, err = e.Covers.Artwork(*edit.CoverID)
			edit.Cover = &cover
		}
		if err == nil {
			err = audio.Rewrite(ctx, source, temp, edit)
		}
		if err == nil {
			err = temp.Sync()
		}
		if err == nil {
			info, err = temp.Stat()
		}
		if err != nil {
			_ = to.Remove(tempName)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return e.writeFailure(ctx, job, record, err)
		}
		if err = syncParent(to, tempName); err != nil {
			return err
		}
		record.TempName = tempName
		record.PublishedStamp = library.Stamp(info)
		record.Stage = "staged"
		record.Extra.PublishedHash, err = fullDigest(ctx, temp)
		if err != nil {
			return err
		}
		if err = e.Store.UpdateRecord(ctx, job, record); err != nil {
			return err
		}
		if err = e.step("staged"); err != nil {
			return err
		}
	}
	if record.Stage == "staged" {
		same := record.Item.Before.Root == record.Item.After.Root && record.Item.Before.RelativePath == record.Item.After.RelativePath
		if !hasStamp(to, record.Item.After.RelativePath, record.PublishedStamp) {
			if !hasStamp(from, record.Item.Before.RelativePath, record.Item.Stamp) {
				_ = to.Remove(record.TempName)
				return e.fail(ctx, job, record, "FILE_CHANGED", "The source file changed before publication.")
			}
			if same {
				err = to.Rename(record.TempName, record.Item.After.RelativePath)
			} else {
				err = to.Link(record.TempName, record.Item.After.RelativePath)
			}
			if errors.Is(err, fs.ErrExist) {
				_ = to.Remove(record.TempName)
				return e.fail(ctx, job, record, "DESTINATION_EXISTS", "The destination is already occupied.")
			}
			if err != nil {
				return e.writeFailure(ctx, job, record, err)
			}
			if err = syncParent(to, record.Item.After.RelativePath); err != nil {
				return err
			}
			if err = e.step("after-publish"); err != nil {
				return err
			}
		} else if err = syncParent(to, record.Item.After.RelativePath); err != nil {
			return err
		}
		record.Stage = "published"
		if err = e.Store.UpdateRecord(ctx, job, record); err != nil {
			return err
		}
	}
	if record.Stage != "published" {
		return errors.New("unexpected write journal state")
	}
	if !hasStamp(to, record.Item.After.RelativePath, record.PublishedStamp) {
		return ErrConflict
	}
	after := record.Item.After
	file, err := to.Open(after.RelativePath)
	if err != nil {
		return err
	}
	metadata, err := audio.Probe(ctx, file)
	file.Close()
	if err != nil {
		return err
	}
	after.Stamp = record.PublishedStamp
	after.Tags = metadata.Tags
	after.DurationMS = metadata.DurationMS
	if metadata.HasCover {
		after.CoverID = after.ID
	} else {
		after.CoverID = ""
	}
	if after.Root != record.Item.Before.Root {
		now := time.Now().UTC()
		after.FinalizedAt = &now
	}
	if record.Item.Before.Root != after.Root || record.Item.Before.RelativePath != after.RelativePath {
		if err = removeExpected(from, record.Item.Before.RelativePath, record.Item.Stamp); err != nil {
			return err
		}
	}
	if record.TempName != "" {
		if err = to.Remove(record.TempName); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err = syncParent(to, record.TempName); err != nil {
			return err
		}
	}
	return e.Store.FinishRecord(ctx, job, record, after)
}

func (e *Engine) openRoot(which string) (*os.Root, error) {
	switch which {
	case "inbox":
		return os.OpenRoot(e.Roots.Inbox)
	case "library":
		return os.OpenRoot(e.Roots.Library)
	}
	return nil, library.ErrInvalid
}

func hasStamp(root *os.Root, path string, expected library.FileStamp) bool {
	info, err := root.Lstat(path)
	return err == nil && info.Mode().IsRegular() && library.Stamp(info) == expected
}

func removeExpected(root *os.Root, path string, expected library.FileStamp) error {
	info, err := root.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return syncParent(root, path)
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || library.Stamp(info) != expected {
		return ErrConflict
	}
	if err = root.Remove(path); err != nil {
		return err
	}
	return syncParent(root, path)
}

func syncParent(root *os.Root, path string) error {
	dir, err := root.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func (e *Engine) fail(ctx context.Context, job string, record Record, code, message string) error {
	record.Stage, record.ErrorCode, record.ErrorMessage = "failed", code, message
	return e.Store.UpdateRecord(ctx, job, record)
}

func (e *Engine) writeFailure(ctx context.Context, job string, record Record, err error) error {
	if errors.Is(err, syscall.ENOSPC) {
		return e.fail(ctx, job, record, "NO_SPACE", "There is not enough space for this operation.")
	}
	return e.fail(ctx, job, record, "IO_ERROR", "The file could not be written safely.")
}

func (e *Engine) snapshotRoot() (*os.Root, error) {
	path := filepath.Join(e.Roots.Data, "undo")
	if err := os.MkdirAll(path, 0o700); err != nil {
		return nil, err
	}
	return os.OpenRoot(path)
}

func (e *Engine) saveSnapshot(name string, value audio.Snapshot) (int64, error) {
	root, err := e.snapshotRoot()
	if err != nil {
		return 0, err
	}
	defer root.Close()
	file, err := root.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	err = json.NewEncoder(file).Encode(value)
	if err == nil {
		err = file.Sync()
	}
	var info fs.FileInfo
	if err == nil {
		info, err = file.Stat()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = syncParent(root, name)
	}
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func (e *Engine) removeSnapshot(name string) {
	if name == "" || filepath.Base(name) != name || !strings.HasSuffix(name, ".json") {
		return
	}
	root, err := e.snapshotRoot()
	if err != nil {
		return
	}
	defer root.Close()
	_ = root.Remove(name)
}

func fullDigest(ctx context.Context, file *os.File) (string, error) {
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	_, err = io.Copy(hash, readerWithContext(ctx, file, info.Size()))
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

type cancelReader struct {
	ctx context.Context
	io.Reader
}

func (r cancelReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(data)
}
func readerWithContext(ctx context.Context, f *os.File, size int64) io.Reader {
	return cancelReader{ctx, io.NewSectionReader(f, 0, size)}
}
