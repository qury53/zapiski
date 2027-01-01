package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/qury53/GC_learn/platform/logger"
)

type CleanUpWorker struct {
	cleaner Cleaner
	log     *logger.Logger
}

type Cleaner interface {
	CleanUpPending(ctx context.Context, batchSize int) (int64, error)
}

const (
	cleanInterval  = time.Second * 30
	workerTTL      = time.Second * 30
	cleanBatchSize = 100
)

func NewCleanUpWorker(
	cleaner Cleaner,
	log *logger.Logger,
) *CleanUpWorker {
	return &CleanUpWorker{
		cleaner: cleaner,
		log:     log,
	}
}

func (w *CleanUpWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(cleanInterval)
	defer ticker.Stop()

	w.runOnce(ctx)

	for {
		select {
		case <-ctx.Done():
			w.log.Info("clean up worker stopped")
			return

		case <-ticker.C:
			w.runOnce(ctx)
		}
	}
}

func (w *CleanUpWorker) runOnce(ctx context.Context) {
	runCtx, cancel := context.WithTimeout(ctx, workerTTL)
	defer cancel()

	cleaned, err := w.cleaner.CleanUpPending(runCtx, cleanBatchSize)
	if err != nil {
		w.log.Warn(
			"failed to clean up pending",
			slog.Any("error", err),
		)
	}

	if cleaned > 0 {
		w.log.Debug(
			"clean up pending completed",
			slog.Int64("amount", cleaned),
		)
	}
}
