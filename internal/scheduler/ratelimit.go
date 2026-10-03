package scheduler

import (
	"context"
	"errors"
	"log"
	"sync"

	"github.com/alitto/pond/v2"
	"golang.org/x/time/rate"
)

type RateLimiter struct {
	mu         sync.Mutex
	limiters   map[string]*rate.Limiter
	workerPool pond.Pool
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		limiters:   make(map[string]*rate.Limiter),
		workerPool: pond.NewPool(2), // TODO: Make this configurable
	}
}

func (rl *RateLimiter) SetLimit(rateLimitKey string, requestsPerSecond int) error {
	lim, createErr := rl.createLimiter(rateLimitKey, requestsPerSecond)
	if createErr != nil {
		return createErr
	}
	rl.limiters[rateLimitKey] = lim
	log.Printf("Rate limit configured for '%s'", rateLimitKey)
	return nil
}

func (rl *RateLimiter) createLimiter(rateLimitKey string, requestsPerSecond int) (*rate.Limiter, error) {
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

func (rl *RateLimiter) getLimiter(rateLimitKey string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	return rl.limiters[rateLimitKey]
}

func (rl *RateLimiter) Do(ctx context.Context, job Job) error {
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
