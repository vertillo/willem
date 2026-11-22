package changes

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"willem/internal/audio"
	"willem/internal/library"
)

func (e *Engine) Undo(ctx context.Context, job string) error {
	if err := e.Store.BeginUndo(ctx, job); err != nil {
		return err
	}
	partial := false
	err := e.eachRecord(ctx, job, func(record Record) error {
		switch record.Stage {
		case "undone", "undo-staged", "undo-published":
			partial = true
		case "applied":
			return e.validateUndo(ctx, record)
		}
		return nil
	})
	if err != nil {
		state := "blocked"
		if partial {
			state = "partial"
		}
		_ = e.Store.FinishUndo(ctx, job, state)
		return err
	}
	err = e.eachRecord(ctx, job, func(record Record) error {
		switch record.Stage {
		case "applied", "undo-staged", "undo-published":
			return e.undoOne(ctx, job, record)
		}
		return nil
	})
	if err != nil {
		_ = e.Store.FinishUndo(ctx, job, "partial")
		return err
	}
	return e.Store.FinishUndo(ctx, job, "undone")
}

func (e *Engine) validateUndo(ctx context.Context, record Record) error {
	source, err := e.openUndoSource(ctx, record)
	if err != nil {
		return err
	}
	source.Close()
	if _, err := e.loadSnapshot(record.SnapshotName); err != nil {
		return ErrConflict
	}
	before, after := record.Item.Before, record.Item.After
	to, err := e.openRoot(before.Root)
	if err != nil {
		return ErrConflict
	}
	defer to.Close()
	if before.Root != after.Root || before.RelativePath != after.RelativePath {
		if _, err := to.Lstat(before.RelativePath); !errors.Is(err, fs.ErrNotExist) {
			return ErrConflict
		}
	}
	return nil
}

func (e *Engine) openUndoSource(ctx context.Context, record Record) (*os.File, error) {
	track := record.Item.After
	root, err := e.openRoot(track.Root)
	if err != nil {
		return nil, ErrConflict
	}
	defer root.Close()
	info, err := root.Lstat(track.RelativePath)
	if err != nil || !info.Mode().IsRegular() {
		return nil, ErrConflict
	}
	file, err := e.openExpected(ctx, track, library.Stamp(info), "")
	if err != nil {
		return nil, ErrConflict
	}
	if library.Stamp(info) != record.PublishedStamp {
		digest, err := library.FileDigest(ctx, file)
		if err != nil || digest != record.Extra.PublishedHash || digest == "" {
			file.Close()
			return nil, ErrConflict
		}
	}
	return file, nil
}

func (e *Engine) undoOne(ctx context.Context, job string, record Record) error {
	before, after := record.Item.Before, record.Item.After
	from, err := e.openRoot(after.Root)
	if err != nil {
		return err
	}
	defer from.Close()
	to, err := e.openRoot(before.Root)
	if err != nil {
		return err
	}
	defer to.Close()
	same := before.Root == after.Root && before.RelativePath == after.RelativePath
	tempName := filepath.Join(filepath.Dir(before.RelativePath), ".willem-undo-"+job+"-"+record.Item.ID+filepath.Ext(before.RelativePath))
	if record.Stage == "applied" {
		source, err := e.openUndoSource(ctx, record)
		if err != nil {
			return err
		}
		defer source.Close()
		info, err := source.Stat()
		if err != nil {
			return err
		}
		record.Extra.UndoSourceStamp = library.Stamp(info)
		snapshot, err := e.loadSnapshot(record.SnapshotName)
		if err != nil {
			return err
		}
		_ = to.Remove(tempName)
		temp, err := to.OpenFile(tempName, os.O_CREATE|os.O_EXCL|os.O_RDWR, info.Mode().Perm())
		if err != nil {
			return err
		}
		defer temp.Close()
		if err = audio.Restore(ctx, source, temp, snapshot); err != nil {
			return err
		}
		if err = temp.Sync(); err != nil {
			return err
		}
		info, err = temp.Stat()
		if err != nil {
			return err
		}
		record.Extra.UndoStamp = library.Stamp(info)
		record.Extra.UndoHash, err = library.FileDigest(ctx, temp)
		if err != nil {
			return err
		}
		record.Stage = "undo-staged"
		if err = syncParent(to, tempName); err != nil {
			return err
		}
		if err = e.Store.UpdateRecord(ctx, job, record); err != nil {
			return err
		}
		if err = e.step("undo-staged"); err != nil {
			return err
		}
	}
	if record.Stage == "undo-staged" {
		written, alreadyPublished := e.writtenStamp(ctx, to, before, record.Extra.UndoStamp, record.Extra.UndoHash)
		if !alreadyPublished {
			if !hasStamp(from, after.RelativePath, record.Extra.UndoSourceStamp) {
				return ErrConflict
			}
			if !hasStamp(to, tempName, record.Extra.UndoStamp) {
				record.Stage = "applied"
				if err = e.Store.UpdateRecord(ctx, job, record); err != nil {
					return err
				}
				return ErrConflict
			}
			if same {
				err = to.Rename(tempName, before.RelativePath)
			} else {
				err = to.Link(tempName, before.RelativePath)
			}
			if errors.Is(err, fs.ErrExist) {
				return ErrConflict
			}
			if err != nil {
				return err
			}
		} else {
			record.Extra.UndoStamp = written
		}
		if err = syncParent(to, before.RelativePath); err != nil {
			return err
		}
		record.Stage = "undo-published"
		if err = e.Store.UpdateRecord(ctx, job, record); err != nil {
			return err
		}
	}
	written, verified := e.writtenStamp(ctx, to, before, record.Extra.UndoStamp, record.Extra.UndoHash)
	if !verified {
		return ErrConflict
	}
	if !same {
		if err = removeExpected(from, after.RelativePath, record.Extra.UndoSourceStamp); err != nil {
			return err
		}
	}
	if err = to.Remove(tempName); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err = syncParent(to, tempName); err != nil {
		return err
	}
	before.Stamp = written
	before.FileDigest = record.Extra.UndoHash
	return e.Store.FinishUndoRecord(ctx, job, record, before)
}

func (e *Engine) loadSnapshot(name string) (audio.Snapshot, error) {
	var snapshot audio.Snapshot
	if name == "" || filepath.Base(name) != name {
		return snapshot, ErrConflict
	}
	root, err := e.snapshotRoot()
	if err != nil {
		return snapshot, err
	}
	defer root.Close()
	file, err := root.Open(name)
	if err != nil {
		return snapshot, err
	}
	defer file.Close()
	err = json.NewDecoder(io.LimitReader(file, 96*1024*1024)).Decode(&snapshot)
	return snapshot, err
}
