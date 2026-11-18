package changes

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

var ErrWorkerBusy = errors.New("file changes are already running")

type Worker struct {
	Engine    *Engine
	Context   context.Context
	Gate      chan struct{}
	SetStatus func(context.Context, string, string, string) error
	mu        sync.Mutex
	active    string
	wg        sync.WaitGroup
}

func (w *Worker) Busy() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.active != ""
}

func (w *Worker) Start(ctx context.Context, id string) error {
	return w.launch(ctx, id, false)
}

func (w *Worker) StartUndo(ctx context.Context, id string) error {
	return w.launch(ctx, id, true)
}

func (w *Worker) launch(ctx context.Context, id string, undo bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.active != "" {
		if w.active == id && !undo {
			return nil
		}
		return ErrWorkerBusy
	}
	if err := w.Context.Err(); err != nil {
		return err
	}
	if undo {
		if err := w.Engine.Store.BeginUndo(ctx, id); err != nil {
			return err
		}
	}
	w.active = id
	w.wg.Go(func() {
		defer func() {
			w.mu.Lock()
			w.active = ""
			w.mu.Unlock()
		}()
		select {
		case w.Gate <- struct{}{}:
			defer func() { <-w.Gate }()
		case <-w.Context.Done():
			return
		}
		if undo {
			if err := w.Engine.Undo(w.Context, id); err != nil {
				slog.Warn("undo paused", "event", "undo_paused", "batch_id", id)
			}
			return
		}
		if err := w.SetStatus(w.Context, id, "running", ""); err != nil {
			return
		}
		started := time.Now()
		err := w.Engine.Apply(w.Context, id)
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if errors.Is(err, ErrUndoQuota) {
			return
		}
		if err == nil {
			err = w.Engine.Store.FinishBatch(ctx, id)
		}
		if err != nil {
			_ = w.SetStatus(ctx, id, "paused", "File operation paused. Resume from History after clearing conflicts.")
			slog.Warn("file operation paused", "event", "write_batch", "batch_id", id, "outcome", "paused", "duration_ms", time.Since(started).Milliseconds(), "retryable", true)
			return
		}
		slog.Info("file operation finished", "event", "write_batch", "batch_id", id, "outcome", "finished", "duration_ms", time.Since(started).Milliseconds())
	})
	return nil
}

func (w *Worker) Wait() { w.wg.Wait() }
