package scheduler

import (
	"context"
	"errors"
	"log"
	"sync"

	"github.com/alitto/pond/v2"
	"golang.org/x/time/rate"
)

// TODO: Add tests

type RateLimiter interface {
	SetLimit(key string, limit int) error
	Do(ctx context.Context, job Job) error
}

type rateLimiter struct {
	mu         sync.Mutex
	limiters   map[string]*rate.Limiter
	workerPool pond.Pool
}

func NewRateLimiter() RateLimiter {
	return &rateLimiter{
		limiters:   make(map[string]*rate.Limiter),
		workerPool: pond.NewPool(2), // TODO: Make this configurable
	}
}

func (rl *rateLimiter) SetLimit(rateLimitKey string, requestsPerSecond int) error {
	lim, createErr := rl.createLimiter(rateLimitKey, requestsPerSecond)
	if createErr != nil {
		return createErr
	}
	rl.limiters[rateLimitKey] = lim
	log.Printf("Rate limit configured for '%s'", rateLimitKey)
	return nil
}

func (rl *rateLimiter) createLimiter(rateLimitKey string, requestsPerSecond int) (*rate.Limiter, error) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	burst := 1 // We don't allow any bursts
	limiter, ok := rl.limiters[rateLimitKey]
	if !ok {
		limit := rate.Limit(requestsPerSecond)
		limiter = rate.NewLimiter(limit, burst)
		rl.limiters[rateLimitKey] = limiter
	}

	return limiter, nil
}

func (rl *rateLimiter) getLimiter(rateLimitKey string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	return rl.limiters[rateLimitKey]
}

func (rl *rateLimiter) Do(ctx context.Context, job Job) error {
	rateLimitKey := job.RateLimitKey()
	limiter := rl.getLimiter(rateLimitKey)
	if limiter == nil {
		return errors.New("No rate limiter configured for '" + rateLimitKey + "'")
	}

	if err := limiter.Wait(ctx); err != nil {
		return err
	}

	rl.workerPool.Submit(func() {
		job.Run(ctx)
	})
	return nil
}

// TODO: Stop the workerPool when the rate limiter is destroyed
