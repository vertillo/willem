package reset

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"

	"willem/internal/jobs"
	"willem/internal/library"
)

type Store interface {
	ResetState(context.Context) (library.ResetState, error)
	BeginReset(context.Context, int64) (library.ResetState, error)
	SetResetPhase(context.Context, int64, string) error
}

type Manager struct {
	ctx     context.Context
	db      Store
	scanner *jobs.Manager
	gate    chan struct{}
	clean   func() error
	pending atomic.Bool
	mu      sync.Mutex
	running bool
	wg      sync.WaitGroup
}

func New(ctx context.Context, db Store, scanner *jobs.Manager, gate chan struct{}, clean func() error) (*Manager, error) {
	state, err := db.ResetState(ctx)
	if err != nil {
		return nil, err
	}
	m := &Manager{ctx: ctx, db: db, scanner: scanner, gate: gate, clean: clean}
	m.pending.Store(state.Pending())
	return m, nil
}

func (m *Manager) State(ctx context.Context) (library.ResetState, error) { return m.db.ResetState(ctx) }

func (m *Manager) Pending() bool { return m.pending.Load() }

func (m *Manager) Begin(ctx context.Context, generation int64) (library.ResetState, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	state, err := m.State(ctx)
	if err != nil {
		return state, false, err
	}
	if generation < 0 || generation > state.Generation || generation < state.Generation-1 {
		return state, false, library.ErrStale
	}
	if state.Pending() || generation < state.Generation {
		return state, false, nil
	}
	if m.running {
		return state, false, library.ResetBusyError{Operation: "current reset"}
	}
	select {
	case m.gate <- struct{}{}:
		defer func() { <-m.gate }()
	default:
		return state, false, library.ResetBusyError{Operation: "library work"}
	}
	next, err := m.db.BeginReset(ctx, generation)
	if err != nil {
		return state, false, err
	}
	if next.Pending() {
		m.pending.Store(true)
	}
	return next, next.Generation != state.Generation, nil
}

func (m *Manager) Recover(ctx context.Context) (bool, error) {
	state, err := m.State(ctx)
	if err != nil {
		return false, err
	}
	if state.Pending() {
		return true, m.Resume(ctx)
	}
	if state.ScanJobID == "" {
		return false, nil
	}
	job, err := m.scanner.ResumeScan(ctx, state.ScanJobID)
	active := job.Status == "queued" || job.Status == "paused" || job.Status == "running"
	return active, err
}

func (m *Manager) Resume(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		return nil
	}
	state, err := m.State(ctx)
	if err != nil || !state.Pending() {
		return err
	}
	if err := m.db.SetResetPhase(ctx, state.Generation, library.ResetCleaning); err != nil {
		return err
	}
	m.running = true
	m.wg.Go(func() {
		defer func() {
			m.mu.Lock()
			m.running = false
			m.mu.Unlock()
		}()
		if m.ctx.Err() != nil {
			return
		}
		phase := library.ResetComplete
		if err := m.clean(); err != nil {
			phase = library.ResetCleanupFailed
			slog.Warn("workspace reset cleanup failed", "event", "workspace_reset", "outcome", "cleanup_failed", "generation", state.Generation)
		}
		if err := m.db.SetResetPhase(m.ctx, state.Generation, phase); err != nil {
			slog.Warn("workspace reset status could not be persisted", "event", "workspace_reset", "outcome", "status_failed", "generation", state.Generation)
			return
		}
		if phase == library.ResetComplete {
			m.pending.Store(false)
			if _, err := m.scanner.ResumeScan(m.ctx, state.ScanJobID); err != nil {
				slog.Warn("could not resume reset scan", "event", "workspace_reset", "outcome", "scan_pending", "generation", state.Generation)
			}
		}
	})
	return nil
}

func (m *Manager) Wait() { m.wg.Wait() }

func CleanArtifacts(dir string, scratch bool) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, name := range []string{"covers", "undo"} {
		if err := root.RemoveAll(name); err != nil {
			return err
		}
	}
	if scratch {
		if err := root.RemoveAll("tmp"); err != nil {
			return err
		}
		if err := root.Mkdir("tmp", 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
	}
	return nil
}
