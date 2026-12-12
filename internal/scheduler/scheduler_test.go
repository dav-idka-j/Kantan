package scheduler

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeRateLimiter struct {
	mu      sync.Mutex
	doCalls []Job
	doErr   error
}

func (f *fakeRateLimiter) SetLimit(key string, limit int) error { return nil }

func (f *fakeRateLimiter) Do(ctx context.Context, job Job) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.doCalls = append(f.doCalls, job)
	return f.doErr
}

func (f *fakeRateLimiter) Close() {}

func (f *fakeRateLimiter) callsCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.doCalls)
}

func TestScheduler_StartPanicsOnInvalidConfig(t *testing.T) {
	t.Run("nil rateLimiter", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("expected panic for nil rateLimiter")
			}
		}()
		s := NewScheduler(time.Second, nil, nil)
		s.Start(context.Background())
	})

	t.Run("non-positive updateInterval", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("expected panic for non-positive updateInterval")
			}
		}()
		s := NewScheduler(0, nil, &fakeRateLimiter{})
		s.Start(context.Background())
	})
}

func TestScheduler_Start(t *testing.T) {
	t.Run("runs non-nil jobs immediately and stops on context cancel", func(t *testing.T) {
		rl := &fakeRateLimiter{}
		j1 := &fakeJob{key: "k1"}
		j2 := &fakeJob{key: "k2"}

		s := NewScheduler(time.Hour, []Job{j1, nil, j2}, rl)

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() {
			s.Start(ctx)
			close(done)
		}()

		// Wait briefly for initial runJobs, then cancel
		deadline := time.Now().Add(time.Second)
		for rl.callsCount() < 2 && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
		}
		cancel()
		<-done

		if got := rl.callsCount(); got != 2 {
			t.Errorf("Do() calls = %d; want 2 (nil job should be skipped)", got)
		}
	})

	t.Run("continues scheduling remaining jobs when Do returns error", func(t *testing.T) {
		rl := &fakeRateLimiter{doErr: errors.New("rate limit error")}
		j1 := &fakeJob{key: "k1"}
		j2 := &fakeJob{key: "k2"}

		s := NewScheduler(time.Hour, []Job{j1, j2}, rl)

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() {
			s.Start(ctx)
			close(done)
		}()

		deadline := time.Now().Add(time.Second)
		for rl.callsCount() < 2 && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
		}
		cancel()
		<-done

		if got := rl.callsCount(); got != 2 {
			t.Errorf("Do() calls = %d; want 2", got)
		}
	})

	t.Run("runs jobs periodically on ticker", func(t *testing.T) {
		rl := &fakeRateLimiter{}
		j1 := &fakeJob{key: "k1"}

		s := NewScheduler(15*time.Millisecond, []Job{j1}, rl)

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() {
			s.Start(ctx)
			close(done)
		}()

		deadline := time.Now().Add(time.Second)
		for rl.callsCount() < 2 && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
		}
		cancel()
		<-done

		if got := rl.callsCount(); got < 2 {
			t.Errorf("Do() calls = %d; want >= 2", got)
		}
	})
}
