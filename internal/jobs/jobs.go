package jobs

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"sync"
	"time"
)

var ErrBusy = errors.New("a scan is already running")
var ErrScanWaiting = errors.New("a file operation must finish before scanning")

const waitMessage = "Waiting for the file operation to finish. Check History for details."

type Scan func(ctx context.Context, root string, markRunning func() error) error

type Job struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	ScanRoot        string `json:"scanRoot,omitempty"`
	Automatic       bool   `json:"automatic,omitempty"`
	Status          string `json:"status"`
	Completed       int    `json:"completed"`
	Total           int    `json:"total"`
	Message         string `json:"message,omitempty"`
	CancelRequested bool   `json:"cancelRequested"`
}

type Store interface {
	CreateJob(context.Context, string, string, bool) (Job, error)
	Job(context.Context, string) (Job, error)
	ActiveJobs(context.Context) ([]Job, error)
	SetJobStatus(context.Context, string, string, string) error
	CancelJob(context.Context, string) error
}

type Manager struct {
	db     Store
	root   context.Context
	scan   Scan
	mu     sync.Mutex
	active string
	stop   context.CancelFunc
	wg     sync.WaitGroup
}

func New(ctx context.Context, db Store, scan Scan) *Manager {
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
			m.launch(job, "")
			return job, nil
		}
	}
	job, err := m.db.CreateJob(ctx, "scan", root, false)
	if err == nil {
		m.launch(job, "")
	}
	return job, err
}

// StartInitialScan covers both roots, even when the interrupted scan covered only one.
func (m *Manager) StartInitialScan(ctx context.Context) (Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active != "" {
		return Job{}, ErrBusy
	}
	active, err := m.db.ActiveJobs(ctx)
	if err != nil {
		return Job{}, err
	}
	var full, scoped Job
	for _, job := range active {
		if job.Kind != "scan" {
			continue
		}
		if job.ScanRoot == "" {
			full = job
		} else if scoped.ID == "" {
			scoped = job
		}
	}
	if full.ID == "" {
		full, err = m.db.CreateJob(ctx, "scan", "", true)
		if err != nil {
			return Job{}, err
		}
	}
	if scoped.ID == "" {
		m.launch(full, "")
	} else {
		m.launch(scoped, full.ID)
	}
	return full, nil
}

func (m *Manager) ResumeScan(ctx context.Context, id string) (Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, err := m.db.Job(ctx, id)
	if err != nil {
		return job, err
	}
	if job.Kind != "scan" || (job.Status != "queued" && job.Status != "paused" && job.Status != "running") {
		return job, nil
	}
	if m.active == id {
		return job, nil
	}
	if m.active != "" {
		return job, ErrBusy
	}
	if err := m.root.Err(); err != nil {
		return job, err
	}
	m.launch(job, "")
	return job, nil
}

func (m *Manager) launch(job Job, nextID string) {
	ctx, cancel := context.WithCancel(m.root)
	m.active, m.stop = job.ID, cancel
	m.wg.Go(func() {
		defer func() {
			cancel()
			m.mu.Lock()
			defer m.mu.Unlock()
			m.active, m.stop = "", nil
			if nextID != "" && m.root.Err() == nil {
				next, err := m.db.Job(m.root, nextID)
				if err == nil && next.Status == "queued" {
					m.launch(next, "")
				}
			}
		}()
		m.runScan(ctx, job)
	})
}

func (m *Manager) setStatus(id, status, message string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	err := m.db.SetJobStatus(ctx, id, status, message)
	if err != nil {
		slog.Warn("could not persist scan status", "event", "scan_status", "operation_id", id, "status", status)
	}
	return err
}

func (m *Manager) runScan(ctx context.Context, job Job) {
	started := time.Now()
	waiting := job.Status == "paused" && job.Message == waitMessage
	var err error
	for ctx.Err() == nil {
		err = m.scan(ctx, job.ScanRoot, func() error {
			if err := ctx.Err(); err != nil {
				return err
			}
			return m.setStatus(job.ID, "running", "")
		})
		if !errors.Is(err, ErrScanWaiting) || job.ScanRoot != "" {
			break
		}
		if !waiting {
			if err = m.setStatus(job.ID, "paused", waitMessage); err != nil {
				return
			}
			slog.Info("library scan waiting", "event", "library_scan_waiting", "operation_id", job.ID, "outcome", "paused")
			waiting = true
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
		}
	}
	switch {
	case m.root.Err() != nil:
		_ = m.setStatus(job.ID, "paused", "Scan will resume after restart.")
	case ctx.Err() != nil:
		background, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		_ = m.db.CancelJob(background, job.ID)
	case err != nil:
		category, message := "scan", "The library could not be scanned. Check the directories and try again."
		switch {
		case errors.Is(err, ErrScanWaiting):
			category, message = "file_operation", "Finish the file operation in History and try scanning again."
		case errors.Is(err, fs.ErrPermission):
			category = "permission"
		case errors.Is(err, fs.ErrNotExist):
			category = "missing_path"
		}
		if m.setStatus(job.ID, "failed", message) == nil {
			slog.Warn("library scan failed", "event", "library_scan", "operation_id", job.ID, "outcome", "failed", "error_code", "SCAN_FAILED", "cause", category, "retryable", true, "duration_ms", time.Since(started).Milliseconds())
		}
	default:
		if m.setStatus(job.ID, "complete", "Library scan complete.") == nil {
			slog.Info("library scan complete", "event", "library_scan", "operation_id", job.ID, "outcome", "complete", "duration_ms", time.Since(started).Milliseconds())
		}
	}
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
