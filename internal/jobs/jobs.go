package jobs

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

var ErrBusy = errors.New("a scan is already running")

type Job struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	ScanRoot        string `json:"scanRoot,omitempty"`
	Status          string `json:"status"`
	Completed       int    `json:"completed"`
	Total           int    `json:"total"`
	Message         string `json:"message,omitempty"`
	CancelRequested bool   `json:"cancelRequested"`
}

type Store interface {
	CreateJob(context.Context, string, string) (Job, error)
	Job(context.Context, string) (Job, error)
	ActiveJobs(context.Context) ([]Job, error)
	SetJobStatus(context.Context, string, string, string) error
	CancelJob(context.Context, string) error
}

type Manager struct {
	db     Store
	root   context.Context
	scan   func(context.Context, string) error
	mu     sync.Mutex
	active string
	stop   context.CancelFunc
	wg     sync.WaitGroup
}

func New(ctx context.Context, db Store, scan func(context.Context, string) error) *Manager {
	return &Manager{db: db, root: ctx, scan: scan}
}

func (m *Manager) StartScan(ctx context.Context, root string) (Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active != "" {
		return Job{}, ErrBusy
	}
	if err := m.root.Err(); err != nil {
		return Job{}, err
	}
	active, err := m.db.ActiveJobs(ctx)
	if err != nil {
		return Job{}, err
	}
	for _, job := range active {
		if job.Kind == "scan" {
			m.launch(job)
			return job, nil
		}
	}
	job, err := m.db.CreateJob(ctx, "scan", root)
	if err == nil {
		m.launch(job)
	}
	return job, err
}

func (m *Manager) launch(job Job) {
	ctx, cancel := context.WithCancel(m.root)
	m.active, m.stop = job.ID, cancel
	m.wg.Go(func() {
		defer func() {
			cancel()
			m.mu.Lock()
			m.active, m.stop = "", nil
			m.mu.Unlock()
		}()
		background, stop := context.WithTimeout(context.Background(), 8*time.Second)
		err := m.db.SetJobStatus(background, job.ID, "running", "")
		stop()
		if err != nil || ctx.Err() != nil {
			return
		}
		started := time.Now()
		err = m.scan(ctx, job.ScanRoot)
		background, stop = context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		switch {
		case m.root.Err() != nil:
			_ = m.db.SetJobStatus(background, job.ID, "paused", "Scan will resume after restart.")
		case errors.Is(ctx.Err(), context.Canceled):
			_ = m.db.CancelJob(background, job.ID)
		case err != nil:
			slog.Warn("library scan failed", "event", "library_scan", "operation_id", job.ID, "outcome", "failed", "error_code", "SCAN_FAILED", "retryable", true, "duration_ms", time.Since(started).Milliseconds())
			_ = m.db.SetJobStatus(background, job.ID, "failed", "The library could not be scanned. Check the directories and try again.")
		default:
			slog.Info("library scan complete", "event", "library_scan", "operation_id", job.ID, "outcome", "complete", "duration_ms", time.Since(started).Milliseconds())
			_ = m.db.SetJobStatus(background, job.ID, "complete", "Library scan complete.")
		}
	})
}

func (m *Manager) Cancel(ctx context.Context, id string) error {
	m.mu.Lock()
	if m.active == id {
		m.stop()
	}
	m.mu.Unlock()
	return m.db.CancelJob(ctx, id)
}

func (m *Manager) Wait() { m.wg.Wait() }
