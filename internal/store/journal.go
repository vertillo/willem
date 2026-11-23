package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"willem/internal/changes"
	"willem/internal/library"
)

func (s *Store) Records(ctx context.Context, id, after string, limit int) ([]changes.Record, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT content,stage,error_code,error_message,snapshot_path,temp_name,snapshot_bytes,published_stamp,journal_extra
		FROM batch_items WHERE job_id=? AND track_id>? ORDER BY track_id LIMIT ?`, id, after, pageLimit(limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []changes.Record
	for rows.Next() {
		var record changes.Record
		var item, stamp, extra string
		if err = rows.Scan(&item, &record.Stage, &record.ErrorCode, &record.ErrorMessage, &record.SnapshotName, &record.TempName, &record.SnapshotBytes, &stamp, &extra); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(item), &record.Item); err != nil {
			return nil, err
		}
		if stamp != "" {
			if err = json.Unmarshal([]byte(stamp), &record.PublishedStamp); err != nil {
				return nil, err
			}
		}
		if err = json.Unmarshal([]byte(extra), &record.Extra); err != nil {
			return nil, err
		}
		result = append(result, record)
	}
	return result, rows.Err()
}

func (s *Store) UpdateRecord(ctx context.Context, id string, record changes.Record) error {
	stamp, err := json.Marshal(record.PublishedStamp)
	if err != nil {
		return err
	}
	extra, err := json.Marshal(record.Extra)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE batch_items SET stage=?,error_code=?,error_message=?,snapshot_path=?,temp_name=?,snapshot_bytes=?,published_stamp=?,journal_extra=? WHERE job_id=? AND track_id=?`,
		record.Stage, record.ErrorCode, record.ErrorMessage, record.SnapshotName, record.TempName, record.SnapshotBytes, string(stamp), string(extra), id, record.Item.ID)
	return err
}

func (s *Store) FinishRecord(ctx context.Context, id string, record changes.Record, track library.Track) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	content, err := json.Marshal(track.Tags)
	if err != nil {
		return err
	}
	var finalized any
	if track.FinalizedAt != nil {
		finalized = track.FinalizedAt.UTC().Format(time.RFC3339Nano)
	}
	res, err := tx.ExecContext(ctx, `UPDATE tracks SET root=?,relative_path=?,revision=revision+1,tags=?,duration_ms=?,cover_id=?,finalized_at=?,probe_error='',size=?,modified_ns=?,device=?,inode=?,file_digest=?
		WHERE id=? AND revision=?`, track.Root, track.RelativePath, string(content), track.DurationMS, track.CoverID, finalized, track.Stamp.Size, track.Stamp.ModifiedNS, track.Stamp.Device, track.Stamp.Inode, track.FileDigest, track.ID, record.Item.Before.Revision)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return library.ErrStale
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM drafts WHERE track_id=?", track.ID); err != nil {
		return err
	}
	record.Item.After = track
	applied, err := json.Marshal(record.Item)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE batch_items SET stage='applied',content=? WHERE job_id=? AND track_id=?", string(applied), id, track.ID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE jobs SET completed=completed+1 WHERE id=?", id); err != nil {
		return err
	}
	if err = advanceGeneration(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) WriteCancelled(ctx context.Context, id string) (bool, error) {
	job, err := s.Job(ctx, id)
	return job.CancelRequested, err
}

func (s *Store) ReserveUndo(ctx context.Context, id string, quota int64) ([]string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var reserved bool
	if err = tx.QueryRowContext(ctx, "SELECT reserved FROM batches WHERE job_id=?", id).Scan(&reserved); err != nil {
		return nil, err
	}
	if reserved {
		return nil, nil
	}
	var wanted, used int64
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(sum(snapshot_bytes),0) FROM batch_items WHERE job_id=?", id).Scan(&wanted); err != nil {
		return nil, err
	}
	if wanted > quota {
		return nil, changes.ErrUndoQuota
	}
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(sum(undo_bytes),0) FROM batches WHERE job_id<>?", id).Scan(&used); err != nil {
		return nil, err
	}
	var prune []string
	for wanted+used > quota {
		var candidate string
		var size int64
		err = tx.QueryRowContext(ctx, `SELECT job_id,undo_bytes FROM batches WHERE job_id<>? AND completed_at IS NOT NULL
			AND undo_bytes>0 AND undo_status NOT IN('running','partial') ORDER BY completed_at,job_id LIMIT 1`, id).Scan(&candidate, &size)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, changes.ErrUndoQuota
		}
		if err != nil {
			return nil, err
		}
		rows, err := tx.QueryContext(ctx, "SELECT snapshot_path FROM batch_items WHERE job_id=? AND snapshot_path<>''", candidate)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var path string
			if err = rows.Scan(&path); err != nil {
				rows.Close()
				return nil, err
			}
			prune = append(prune, path)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE batch_items SET snapshot_path='',snapshot_bytes=0 WHERE job_id=?", candidate); err != nil {
			return nil, err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE batches SET undo_bytes=0,undo_status='expired' WHERE job_id=?", candidate); err != nil {
			return nil, err
		}
		used -= size
	}
	if _, err = tx.ExecContext(ctx, "UPDATE batches SET undo_bytes=?,reserved=1 WHERE job_id=?", wanted, id); err != nil {
		return nil, err
	}
	return prune, tx.Commit()
}

func (s *Store) FinishBatch(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var applied, failed, skipped int
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE(sum(stage='applied'),0),COALESCE(sum(stage='failed'),0),COALESCE(sum(stage='skipped'),0)
		FROM batch_items WHERE job_id=?`, id).Scan(&applied, &failed, &skipped); err != nil {
		return err
	}
	status := "complete"
	if skipped > 0 {
		status = "cancelled"
	} else if failed > 0 {
		if applied > 0 {
			status = "partial"
		} else {
			status = "failed"
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE jobs SET status=?,completed=? WHERE id=?", status, applied+failed, id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE batches SET completed_at=?,undo_bytes=COALESCE((SELECT sum(snapshot_bytes) FROM batch_items WHERE job_id=? AND stage='applied'),0) WHERE job_id=?", time.Now().UnixNano(), id, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ActiveBatches(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT job_id FROM batches WHERE completed_at IS NULL ORDER BY rowid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, rows.Err()
}

func pendingFileOperation(ctx context.Context, db queryRower) (bool, error) {
	var pending bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM batches WHERE completed_at IS NULL OR undo_status IN ('running','partial')
			OR EXISTS (SELECT 1 FROM batch_items WHERE job_id=batches.job_id
				AND stage IN ('staged','published','undo-staged','undo-published'))
	)`).Scan(&pending)
	return pending, err
}

func (s *Store) PendingFileOperation(ctx context.Context) (bool, error) {
	return pendingFileOperation(ctx, s.db)
}
