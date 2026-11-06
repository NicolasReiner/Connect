// Package worker runs background expiry and completion jobs.
package worker

import (
	"context"
	"log/slog"
	"time"
)

// IntroExpiry is the narrow contract used by the worker.
type IntroExpiry interface {
	ExpireAll(ctx context.Context) (int, error)
}

// ChatCompletion auto-completes inactive chats.
type ChatCompletion interface {
	CompleteInactive(ctx context.Context) (int, error)
}

// Worker periodically executes idempotent maintenance jobs.
type Worker struct {
	intros   IntroExpiry
	chats    ChatCompletion
	logger   *slog.Logger
	interval time.Duration
}

// New constructs the worker via dependency injection.
func New(intros IntroExpiry, chats ChatCompletion, logger *slog.Logger, interval time.Duration) *Worker {
	if interval <= 0 {
		interval = time.Minute
	}
	return &Worker{intros: intros, chats: chats, logger: logger, interval: interval}
}

// Run blocks until the context is cancelled.
func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	w.runOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.runOnce(ctx)
		}
	}
}

func (w *Worker) runOnce(ctx context.Context) {
	runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if expired, err := w.intros.ExpireAll(runCtx); err != nil {
		w.logger.Error("intro expiry failed", "error", err.Error())
	} else if expired > 0 {
		w.logger.Info("intros expired", "count", expired)
	}
	if completed, err := w.chats.CompleteInactive(runCtx); err != nil {
		w.logger.Error("chat auto-completion failed", "error", err.Error())
	} else if completed > 0 {
		w.logger.Info("chats auto-completed", "count", completed)
	}
}
