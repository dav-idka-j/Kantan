package scheduler

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/alitto/pond/v2"
)

type fakeJob struct {
	key  string
	runs atomic.Int32
}

func (j *fakeJob) Run(ctx context.Context) {
	j.runs.Add(1)
}

func (j *fakeJob) RateLimitKey() string {
	return j.key
}

func TestRateLimiter(t *testing.T) {
	t.Run("Do returns error when no limiter configured for key", func(t *testing.T) {
		pool := pond.NewPool(1)
		defer pool.StopAndWait()

		rl := NewRateLimiter(pool)
		job := &fakeJob{key: "unknown"}

		err := rl.Do(context.Background(), job)
		if err == nil {
			t.Fatal("Do() error = nil; want error")
		}
		if job.runs.Load() != 0 {
			t.Errorf("job.runs = %d; want 0", job.runs.Load())
		}
	})

	t.Run("SetLimit and Do executes job in worker pool", func(t *testing.T) {
		pool := pond.NewPool(2)
		rl := NewRateLimiter(pool)

		if err := rl.SetLimit("gelbooru:", 10); err != nil {
			t.Fatalf("SetLimit() unexpected error: %v", err)
		}

		job := &fakeJob{key: "gelbooru:"}
		if err := rl.Do(context.Background(), job); err != nil {
			t.Fatalf("Do() unexpected error: %v", err)
		}

		rl.Close()

		if job.runs.Load() != 1 {
			t.Errorf("job.runs = %d; want 1", job.runs.Load())
		}
	})

	t.Run("Do returns error when context is cancelled", func(t *testing.T) {
		pool := pond.NewPool(1)
		defer pool.StopAndWait()

		rl := NewRateLimiter(pool)
		_ = rl.SetLimit("gelbooru:", 1)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		job := &fakeJob{key: "gelbooru:"}
		err := rl.Do(ctx, job)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v; want %v", err, context.Canceled)
		}
	})
}
