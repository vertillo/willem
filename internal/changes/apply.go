package changes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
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
	SourceStamp     library.FileStamp
	UndoStamp       library.FileStamp
	UndoSourceStamp library.FileStamp
	UndoHash        string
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
	SetJobStatus(context.Context, string, string, string) error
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
	stop, err := e.Store.WriteCancelled(ctx, job)
	if err != nil {
		return err
	}
	var pruned []string
	if !stop {
		err = e.preflight(ctx, job, quota)
		if err == nil {
			pruned, err = e.Store.ReserveUndo(ctx, job, quota)
		}
	}
	if err != nil {
		if errors.Is(err, ErrUndoQuota) {
			_ = e.eachRecord(ctx, job, func(record Record) error {
				if record.Stage != "reserved" && record.Stage != "planned" {
					return nil
				}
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
			e.removeSnapshot(record.SnapshotName)
			record.Stage, record.SnapshotName, record.SnapshotBytes = "skipped", "", 0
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
	var recoveryErr error
	for _, id := range batches {
		started := time.Now()
		err = e.Apply(ctx, id)
		if errors.Is(err, ErrUndoQuota) {
			continue
		}
		if err == nil {
			err = e.Store.FinishBatch(ctx, id)
		}
		if err != nil {
			durable, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			statusErr := e.Store.SetJobStatus(durable, id, "paused", "File operation paused. Resume from History after clearing conflicts.")
			cancel()
			recoveryErr = errors.Join(recoveryErr, err, statusErr)
			slog.Warn("file recovery paused", "event", "write_recovery", "batch_id", id, "outcome", "paused", "error_code", "RECOVERY_PAUSED", "retryable", true, "duration_ms", time.Since(started).Milliseconds())
			continue
		}
		slog.Info("file recovery completed", "event", "write_recovery", "batch_id", id, "outcome", "complete", "duration_ms", time.Since(started).Milliseconds())
	}
	return recoveryErr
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

func (e *Engine) preflight(ctx context.Context, job string, quota int64) error {
	var bytes int64
	return e.eachRecord(ctx, job, func(record Record) error {
		bytes += record.SnapshotBytes
		if bytes > quota {
			return ErrUndoQuota
		}
		if record.Stage != "planned" {
			return nil
		}
		file, err := e.openExpected(ctx, record.Item.Before, record.Item.Stamp, record.Item.SourceDigest)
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
		if err = e.Store.UpdateRecord(ctx, job, record); err != nil {
			return err
		}
		bytes += size
		if bytes > quota {
			return ErrUndoQuota
		}
		return nil
	})
}

func (e *Engine) openExpected(ctx context.Context, track library.Track, stamp library.FileStamp, digest string) (*os.File, error) {
	track.Stamp = stamp
	track.FileDigest = digest
	return library.OpenAudio(ctx, e.Roots, track)
}

func (e *Engine) writtenStamp(ctx context.Context, root *os.Root, track library.Track, expected library.FileStamp, digest string) (library.FileStamp, bool) {
	if hasStamp(root, track.RelativePath, expected) {
		return expected, true
	}
	file, err := e.openExpected(ctx, track, expected, digest)
	if err != nil {
		return expected, false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return expected, false
	}
	return library.Stamp(info), true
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
	sourceStamp := record.Extra.SourceStamp
	if sourceStamp == (library.FileStamp{}) {
		sourceStamp = record.Item.Stamp
	}
	if record.Stage == "reserved" {
		source, err := e.openExpected(ctx, record.Item.Before, sourceStamp, record.Item.SourceDigest)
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
			sourceStamp = library.Stamp(info)
			record.Extra.SourceStamp = sourceStamp
			err = temp.Chmod(info.Mode().Perm())
		}
		edit := record.Item.Edit
		if err == nil && edit.CoverID != nil && *edit.CoverID != "" {
			cover, coverErr := e.Covers.Artwork(*edit.CoverID)
			if coverErr != nil {
				_ = to.Remove(tempName)
				return e.fail(ctx, job, record, "COVER_UNAVAILABLE", "The approved cover is missing or invalid. Choose the cover again.")
			}
			cover, coverErr = cover.ForFormat(record.Item.Before.Format)
			if coverErr != nil {
				_ = to.Remove(tempName)
				return e.fail(ctx, job, record, "COVER_UNAVAILABLE", "The approved cover cannot be embedded in this format. Choose a smaller PNG or JPEG.")
			}
			edit.Cover = &cover
		}
		if err == nil {
			err = audio.Rewrite(ctx, source, temp, edit)
		}
		if err == nil {
			var coverErr error
			if edit.CoverID != nil {
				coverErr = audio.VerifyFrontArtwork(temp, edit.Cover)
			} else if record.Item.Before.CoverID != "" {
				coverErr = audio.VerifyPreservedFrontArtwork(source, temp)
			}
			if coverErr != nil {
				_ = to.Remove(tempName)
				return e.fail(ctx, job, record, "COVER_MISMATCH", "The written cover differs from the approved edit. The source file was preserved.")
			}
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
		record.Extra.PublishedHash, err = library.FileDigest(ctx, temp)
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
		written, alreadyPublished := e.writtenStamp(ctx, to, record.Item.After, record.PublishedStamp, record.Extra.PublishedHash)
		if !alreadyPublished {
			if !hasStamp(from, record.Item.Before.RelativePath, sourceStamp) {
				_ = to.Remove(record.TempName)
				return e.fail(ctx, job, record, "FILE_CHANGED", "The source file changed before publication.")
			}
			if !hasStamp(to, record.TempName, record.PublishedStamp) {
				_ = to.Remove(record.TempName)
				return e.fail(ctx, job, record, "STAGING_CHANGED", "The staged file changed and was not published.")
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
		} else {
			record.PublishedStamp = written
			if err = syncParent(to, record.Item.After.RelativePath); err != nil {
				return err
			}
		}
		record.Stage = "published"
		if err = e.Store.UpdateRecord(ctx, job, record); err != nil {
			return err
		}
	}
	if record.Stage != "published" {
		return errors.New("unexpected write journal state")
	}
	after := record.Item.After
	file, err := e.openExpected(ctx, after, record.PublishedStamp, record.Extra.PublishedHash)
	if err != nil {
		return ErrConflict
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return err
	}
	metadata, err := audio.Probe(ctx, file)
	if err != nil {
		file.Close()
		return err
	}
	after.Stamp = library.Stamp(info)
	after.FileDigest = record.Extra.PublishedHash
	after.Tags = metadata.Tags
	after.DurationMS = metadata.DurationMS
	if record.Item.Edit.CoverID != nil && *record.Item.Edit.CoverID == "" {
		after.CoverID = ""
	} else if metadata.HasCover {
		if len(after.CoverID) == 2*sha256.Size {
			if art, err := audio.EmbeddedArtwork(file); err == nil {
				sum := sha256.Sum256(art.Data)
				after.CoverID = hex.EncodeToString(sum[:])
			} else {
				after.CoverID = after.ID
			}
		} else {
			after.CoverID = after.ID
		}
	} else {
		after.CoverID = ""
	}
	file.Close()
	if after.Root != record.Item.Before.Root {
		now := time.Now().UTC()
		after.FinalizedAt = &now
	}
	if record.Item.Before.Root != after.Root || record.Item.Before.RelativePath != after.RelativePath {
		if err = removeExpected(from, record.Item.Before.RelativePath, sourceStamp); err != nil {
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
	slog.Warn("file write failed", "event", "write_file", "batch_id", job, "file_id", record.Item.ID, "stage", record.Stage, "outcome", "failed", "error_code", code, "retryable", true)
	snapshot := record.SnapshotName
	record.SnapshotName, record.SnapshotBytes = "", 0
	record.Stage, record.ErrorCode, record.ErrorMessage = "failed", code, message
	if err := e.Store.UpdateRecord(ctx, job, record); err != nil {
		return err
	}
	e.removeSnapshot(snapshot)
	return nil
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
