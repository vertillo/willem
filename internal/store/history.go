package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"willem/internal/changes"
	"willem/internal/jobs"
	"willem/internal/library"
)

type BatchHistory struct {
	jobs.Job
	Operation     string `json:"operation"`
	UndoBytes     int64  `json:"undoBytes"`
	UndoStatus    string `json:"undoStatus"`
	UndoAvailable bool   `json:"undoAvailable"`
}

type History struct {
	Batches   []BatchHistory `json:"batches"`
	UndoBytes int64          `json:"undoBytes"`
	UndoQuota int64          `json:"undoQuota"`
}

func (s *Store) History(ctx context.Context, offset, limit int) (History, error) {
	h := History{Batches: []BatchHistory{}, UndoQuota: changes.UndoQuota}
	if offset < 0 {
		return h, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return h, err
	}
	defer tx.Rollback()
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(sum(undo_bytes),0) FROM batches").Scan(&h.UndoBytes); err != nil {
		return h, err
	}
	var eligible string
	err = tx.QueryRowContext(ctx, `SELECT job_id FROM batches WHERE completed_at IS NOT NULL AND undo_bytes>0
		AND undo_status<>'undone' AND EXISTS(SELECT 1 FROM batch_items WHERE job_id=batches.job_id
		AND stage IN('applied','undo-staged','undo-published')) ORDER BY completed_at DESC,job_id LIMIT 1`).Scan(&eligible)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return h, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT j.id,j.kind,j.status,j.completed,j.total,j.message,j.cancel_requested,b.operation,b.undo_bytes,b.undo_status
		FROM batches b JOIN jobs j ON j.id=b.job_id ORDER BY j.created_at DESC,j.rowid DESC LIMIT ? OFFSET ?`, pageLimit(limit), offset)
	if err != nil {
		return h, err
	}
	defer rows.Close()
	for rows.Next() {
		var b BatchHistory
		if err = rows.Scan(&b.ID, &b.Kind, &b.Status, &b.Completed, &b.Total, &b.Message, &b.CancelRequested, &b.Operation, &b.UndoBytes, &b.UndoStatus); err != nil {
			return h, err
		}
		b.UndoAvailable = b.ID == eligible && b.UndoStatus != "running"
		h.Batches = append(h.Batches, b)
	}
	return h, rows.Err()
}

func (s *Store) RetryScope(ctx context.Context, batch string) (library.Scope, string, error) {
	var scope library.Scope
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return scope, "", err
	}
	defer tx.Rollback()
	var op string
	err = tx.QueryRowContext(ctx, "SELECT operation FROM batches WHERE job_id=?", batch).Scan(&op)
	if errors.Is(err, sql.ErrNoRows) {
		return scope, "", library.ErrNotFound
	}
	if err != nil {
		return scope, "", err
	}
	view := "inbox"
	if op == changes.LibraryEdit {
		view = "library"
	}
	query := library.Query{View: view}
	filter, err := json.Marshal(query)
	if err != nil {
		return scope, "", err
	}
	id := newID()
	if _, err = tx.ExecContext(ctx, "INSERT INTO selections(id,root,filter,modified_at) VALUES(?,?,?,?)", id, view, string(filter), time.Now().Unix()); err != nil {
		return scope, "", err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO selection_tracks(selection_id,track_id) SELECT ?,t.id FROM batch_items b JOIN tracks t ON t.id=b.track_id
		WHERE b.job_id=? AND b.stage='failed' AND t.root=?`, id, batch, view); err != nil {
		return scope, "", err
	}
	scope, err = s.scopeStats(ctx, tx, id, query)
	if err != nil {
		return scope, "", err
	}
	if scope.Selected == 0 {
		return scope, "", library.ErrNotFound
	}
	return scope, op, tx.Commit()
}

func (s *Store) HistoryFiles(ctx context.Context, id string, offset, limit int) ([]changes.Record, error) {
	if offset < 0 {
		return nil, library.ErrInvalid
	}
	if offset == 0 {
		return s.Records(ctx, id, "", limit)
	}
	var cursor string
	err := s.db.QueryRowContext(ctx, "SELECT track_id FROM batch_items WHERE job_id=? ORDER BY track_id LIMIT 1 OFFSET ?", id, offset-1).Scan(&cursor)
	if errors.Is(err, sql.ErrNoRows) {
		return []changes.Record{}, nil
	}
	if err != nil {
		return nil, err
	}
	return s.Records(ctx, id, cursor, limit)
}
