package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"willem/internal/jobs"
	"willem/internal/library"
)

const jobColumns = "id,kind,status,completed,total,message,cancel_requested,scan_root,automatic"

func readJob(row trackScanner) (jobs.Job, error) {
	var job jobs.Job
	err := row.Scan(&job.ID, &job.Kind, &job.Status, &job.Completed, &job.Total, &job.Message, &job.CancelRequested, &job.ScanRoot, &job.Automatic)
	if errors.Is(err, sql.ErrNoRows) {
		err = library.ErrNotFound
	}
	return job, err
}

func (s *Store) CreateJob(ctx context.Context, kind, scanRoot string, automatic bool) (jobs.Job, error) {
	job := jobs.Job{ID: newID(), Kind: kind, Status: "queued", ScanRoot: scanRoot, Automatic: automatic}
	_, err := s.db.ExecContext(ctx, "INSERT INTO jobs(id,kind,status,created_at,scan_root,automatic) VALUES(?,?,?,?,?,?)", job.ID, job.Kind, job.Status, time.Now().Unix(), scanRoot, automatic)
	return job, err
}

func (s *Store) Job(ctx context.Context, id string) (jobs.Job, error) {
	return readJob(s.db.QueryRowContext(ctx, "SELECT "+jobColumns+" FROM jobs WHERE id=?", id))
}

func (s *Store) ActiveJobs(ctx context.Context) ([]jobs.Job, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+jobColumns+" FROM jobs WHERE status IN ('queued','running','paused') ORDER BY created_at,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []jobs.Job{}
	for rows.Next() {
		job, err := readJob(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, job)
	}
	return result, rows.Err()
}

func (s *Store) SetJobStatus(ctx context.Context, id, status, message string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE jobs SET status=?,message=? WHERE id=? AND (kind='changes' OR NOT cancel_requested)", status, message, id)
	return err
}

func (s *Store) CancelJob(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE jobs SET cancel_requested=1,
		status=CASE WHEN kind='changes' THEN status ELSE 'cancelled' END,
		message=CASE WHEN kind='changes' THEN 'Stopping before the next file.' ELSE 'Operation cancelled.' END WHERE id=? AND status IN ('queued','running','paused')`, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		_, err = s.Job(ctx, id)
	}
	return err
}
