package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"willem/internal/library"
)

func readReset(ctx context.Context, db queryRower) (library.ResetState, error) {
	var state library.ResetState
	err := db.QueryRowContext(ctx, "SELECT generation,phase,scan_job_id FROM workspace_reset WHERE slot=1").
		Scan(&state.Generation, &state.Phase, &state.ScanJobID)
	return state, err
}

func (s *Store) ResetState(ctx context.Context) (library.ResetState, error) {
	return readReset(ctx, s.db)
}

func (s *Store) BeginReset(ctx context.Context, expectedGeneration int64) (library.ResetState, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return library.ResetState{}, err
	}
	defer tx.Rollback()
	state, err := readReset(ctx, tx)
	if err != nil {
		return state, err
	}
	if expectedGeneration < 0 || expectedGeneration > state.Generation || expectedGeneration < state.Generation-1 {
		return state, library.ErrStale
	}
	if state.Pending() || expectedGeneration < state.Generation {
		return state, nil
	}

	var operation string
	err = tx.QueryRowContext(ctx, `SELECT 'file operation' FROM batches
		WHERE completed_at IS NULL OR undo_status='running' OR EXISTS (
			SELECT 1 FROM batch_items WHERE job_id=batches.job_id AND stage IN ('staged','published','undo-staged','undo-published')
		)
		UNION ALL
		SELECT CASE kind WHEN 'scan' THEN 'library scan' WHEN 'search' THEN 'match search' ELSE 'file operation' END
		FROM jobs WHERE status IN ('queued','running','paused') LIMIT 1`).Scan(&operation)
	if err == nil {
		return state, library.ResetBusyError{Operation: operation}
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return state, err
	}

	_, err = tx.ExecContext(ctx, `
		DELETE FROM notifications;
		UPDATE notification_reads SET through=0 WHERE id=1;
		DELETE FROM batch_items;
		DELETE FROM batches;
		DELETE FROM previews;
		DELETE FROM jobs;
		DELETE FROM selections;
		DELETE FROM tracks;
		DELETE FROM settings;
		DELETE FROM saved_views;
		UPDATE library_state SET generation=generation+1 WHERE slot=1;
	`)
	if err != nil {
		return state, err
	}
	next := library.ResetState{Generation: state.Generation + 1, Phase: library.ResetCleaning, ScanJobID: newID()}
	if _, err = tx.ExecContext(ctx, "INSERT INTO jobs(id,kind,status,created_at) VALUES(?,'scan','queued',?)", next.ScanJobID, time.Now().Unix()); err != nil {
		return state, err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE workspace_reset SET generation=?,phase=?,scan_job_id=? WHERE slot=1", next.Generation, next.Phase, next.ScanJobID); err != nil {
		return state, err
	}
	if err = tx.Commit(); err != nil {
		return state, err
	}
	return next, nil
}

func (s *Store) SetResetPhase(ctx context.Context, generation int64, phase string) error {
	result, err := s.db.ExecContext(ctx, "UPDATE workspace_reset SET phase=? WHERE slot=1 AND generation=?", phase, generation)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count != 1 {
		return library.ErrStale
	}
	return err
}
