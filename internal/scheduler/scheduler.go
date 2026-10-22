package scheduler

import (
	"context"
	"log"
	"time"
)

// TODO: Add tests

// For dependency injection
type SchedulerFactory func(
	updateInterval time.Duration,
	jobs []Job,
	rateLimiter RateLimiter,
) Scheduler

type Scheduler interface {
	Start(context.Context)
}

type scheduler struct {
	updateInterval time.Duration
	jobs           []Job
	rateLimiter    RateLimiter
}

// TODO: Use go-cron?
func NewScheduler(updateInterval time.Duration, jobs []Job, rateLimiter RateLimiter) Scheduler {
	return &scheduler{
		updateInterval: updateInterval,
		jobs:           jobs,
		rateLimiter:    rateLimiter,
	}
}

func (s *scheduler) runJobs(ctx context.Context) {
	for _, job := range s.jobs {
		if job == nil {
			log.Printf("scheduler: job is nil, skipping...")
			continue
		}
		log.Printf("scheduler: Starting job with rlk %s", job.RateLimitKey()) // TODO: Don't use rlk here, instead make it so jobs have a unique id
		err := s.rateLimiter.Do(ctx, job)
		if err != nil {
			log.Printf("scheduler: Failed to schedule job %s - %v", job.RateLimitKey(), err) // TODO: Don't use rlk here, instead make it so jobs have a unique id
		}
	}
}

// TODO: Instead of having a global timer, maybe we should schedule per feed?
func (s *scheduler) Start(ctx context.Context) {
	if s.rateLimiter == nil {
		panic("scheduler: nil rate limiter")
	}
	if s.updateInterval <= 0 {
		panic("scheduler: update interval must be positive")
	}
	log.Printf("Schedule started (interval: %v)", s.updateInterval)

	s.runJobs(ctx) // TODO: Calculate if we need to delay first before triggering the first run

	ticker := time.NewTicker(s.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.runJobs(ctx)

		case <-ctx.Done():
			return
		}
	}
}
