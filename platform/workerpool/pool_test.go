package workerpool_test

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/platform/workerpool"
)

// testLogger создаёт логгер, который не засоряет вывод тестов
// информационными сообщениями.
func testLogger() *logger.Logger {
	return logger.New(
		&logger.Config{LogLevel: int(slog.LevelError)},
		"workerpool-test",
	)
}

// TestPoolProcessesAllJobs — основной сценарий:
// кладём 50 задач, пул с 2 воркерами должен обработать все.
func TestPoolProcessesAllJobs(t *testing.T) {
	t.Parallel()

	var processed atomic.Int64

	pool, err := workerpool.New(
		workerpool.Config{
			Workers:    2,
			QueueSize:  50,
			JobTimeout: 2 * time.Second,
		},
		testLogger(),
		func(_ context.Context, _ int64) error {
			processed.Add(1)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	pool.Start()

	for i := int64(0); i < 50; i++ {
		if err := pool.Submit(i); err != nil {
			t.Fatalf("Submit(%d) error = %v", i, err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}

	if got := processed.Load(); got != 50 {
		t.Fatalf("processed = %d, want 50", got)
	}
}

// TestPoolQueueFull — если очередь заполнена, Submit не блокируется,
// а сразу возвращает ErrQueueFull.
func TestPoolQueueFull(t *testing.T) {
	t.Parallel()

	pool, err := workerpool.New(
		workerpool.Config{
			Workers:    1,
			QueueSize:  3,
			JobTimeout: time.Second,
		},
		testLogger(),
		func(_ context.Context, _ int64) error { return nil },
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	// Воркеров не запускаем: никто не разбирает очередь.
	for i := int64(0); i < 3; i++ {
		if err := pool.Submit(i); err != nil {
			t.Fatalf("Submit(%d) error = %v", i, err)
		}
	}

	if err := pool.Submit(99); !errors.Is(err, workerpool.ErrQueueFull) {
		t.Fatalf("Submit() error = %v, want ErrQueueFull", err)
	}
}

// TestPoolStopped — после Stop новые задачи не принимаются.
func TestPoolStopped(t *testing.T) {
	t.Parallel()

	pool, err := workerpool.New(
		workerpool.Config{
			Workers:    1,
			QueueSize:  1,
			JobTimeout: time.Second,
		},
		testLogger(),
		func(_ context.Context, _ int64) error { return nil },
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	pool.Start()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}

	if err := pool.Submit(1); !errors.Is(err, workerpool.ErrStopped) {
		t.Fatalf("Submit() error = %v, want ErrStopped", err)
	}
}

// TestPoolSurvivesPanic — паника в одной задаче не убивает воркер:
// следующая задача должна быть обработана.
func TestPoolSurvivesPanic(t *testing.T) {
	t.Parallel()

	var processed atomic.Int64

	pool, err := workerpool.New(
		workerpool.Config{
			Workers:    1,
			QueueSize:  2,
			JobTimeout: time.Second,
		},
		testLogger(),
		func(_ context.Context, job int64) error {
			if job == 1 {
				panic("boom")
			}

			processed.Add(1)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	pool.Start()

	if err := pool.Submit(1); err != nil { // упадёт
		t.Fatalf("Submit(1) error = %v", err)
	}
	if err := pool.Submit(2); err != nil { // должен обработаться
		t.Fatalf("Submit(2) error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}

	if got := processed.Load(); got != 1 {
		t.Fatalf("processed = %d, want 1", got)
	}
}

// TestPoolJobTimeout — задача получает контекст с таймаутом,
// и он действительно отменяется.
func TestPoolJobTimeout(t *testing.T) {
	t.Parallel()

	var sawDeadline atomic.Bool

	pool, err := workerpool.New(
		workerpool.Config{
			Workers:    1,
			QueueSize:  1,
			JobTimeout: 50 * time.Millisecond,
		},
		testLogger(),
		func(ctx context.Context, _ int64) error {
			<-ctx.Done()
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				sawDeadline.Store(true)
			}
			return ctx.Err()
		},
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	pool.Start()

	if err := pool.Submit(1); err != nil {
		t.Fatalf("Submit() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}

	if !sawDeadline.Load() {
		t.Fatal("handler did not see context deadline")
	}
}
