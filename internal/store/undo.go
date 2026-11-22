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

func (s *Store) BeginUndo(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var active int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM batches WHERE completed_at IS NULL").Scan(&active); err != nil {
		return err
	}
	if active > 0 {
		return library.ErrStale
	}
	var latest string
	err = tx.QueryRowContext(ctx, `SELECT job_id FROM batches WHERE completed_at IS NOT NULL AND undo_bytes>0
		AND undo_status<>'undone' AND EXISTS(SELECT 1 FROM batch_items WHERE job_id=batches.job_id
		AND stage IN('applied','undo-staged','undo-published')) ORDER BY completed_at DESC,job_id LIMIT 1`).Scan(&latest)
	if errors.Is(err, sql.ErrNoRows) {
		return library.ErrNotFound
	}
	if err != nil {
		return err
	}
	if latest != id {
		return library.ErrStale
	}
	if _, err = tx.ExecContext(ctx, "UPDATE batches SET undo_status='running' WHERE job_id=?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) FinishUndo(ctx context.Context, id, state string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE batches SET undo_status=? WHERE job_id=?", state, id)
	return err
}

func (s *Store) ActiveUndos(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT job_id FROM batches WHERE undo_status='running' ORDER BY completed_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) FinishUndoRecord(ctx context.Context, id string, record changes.Record, track library.Track) error {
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
	err = tx.QueryRowContext(ctx, `UPDATE tracks SET root=?,relative_path=?,revision=revision+1,tags=?,duration_ms=?,cover_id=?,finalized_at=?,probe_error='',size=?,modified_ns=?,device=?,inode=?,file_digest=?
		WHERE id=? AND root=? AND relative_path=? RETURNING revision`, track.Root, track.RelativePath, string(content), track.DurationMS, track.CoverID, finalized, track.Stamp.Size, track.Stamp.ModifiedNS, track.Stamp.Device, track.Stamp.Inode, track.FileDigest, track.ID, record.Item.After.Root, record.Item.After.RelativePath).Scan(&track.Revision)
	if err != nil {
		return err
	}
	var hasDraft bool
	if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM drafts WHERE track_id=?)", track.ID).Scan(&hasDraft); err != nil {
		return err
	}
	if track.Root == "inbox" && !hasDraft {
		draft := record.Item.Draft
		draft.TrackID = track.ID
		draft.TrackRevision = track.Revision
		draft.ApprovedRevision = 0
		draft.Version++
		if err = saveDraft(ctx, tx, draft); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE batch_items SET stage='undone' WHERE job_id=? AND track_id=?", id, track.ID); err != nil {
		return err
	}
	if err = advanceGeneration(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}
