package scheduler

import "context"

type Job interface {
	Run(ctx context.Context)
	RateLimitKey() string
}
