package gelbooru

import (
	"context"
	"testing"
	"time"

	"nihas101.de/kantan/internal/common"
	"nihas101.de/kantan/internal/scheduler"
)

type fakeJob struct {
	rateLimitKey string
	runCalls     int
	lastContext  context.Context
}

func (j *fakeJob) Run(ctx context.Context) {
	j.runCalls++
	j.lastContext = ctx
}

func (j *fakeJob) RateLimitKey() string {
	return j.rateLimitKey
}

type fakeScheduler struct {
	started bool
	ctx     context.Context
}

func (s *fakeScheduler) Start(ctx context.Context) {
	s.started = true
	s.ctx = ctx
}

type fakeRateLimiter struct {
	setLimitCalls []setLimitCall
	err           error
	doCalls       int
}

type setLimitCall struct {
	key   string
	limit int
}

func (r *fakeRateLimiter) SetLimit(key string, limit int) error {
	r.setLimitCalls = append(r.setLimitCalls, setLimitCall{
		key:   key,
		limit: limit,
	})

	return r.err
}

func (r *fakeRateLimiter) Do(
	ctx context.Context,
	job scheduler.Job,
) error {
	r.doCalls++
	return nil
}

func TestGelbooruScheduleFeeds(t *testing.T) {
	ctx := context.Background()
	rateLimiter := &fakeRateLimiter{}

	var fetcherCalls int
	var receivedJobs []scheduler.Job
	var fakeSched fakeScheduler

	g := &gelbooru{
		apiKey:     "test-key",
		userId:     "user-123",
		fetchLimit: 10,
		feeds: map[string]common.GeneralFeed{
			"1": &gelbooruFeed{},
			"2": &gelbooruFeed{},
		},

		newFeedFetcher: func(
			feed common.GeneralFeed,
			apiKey string,
			userID string,
			fetchLimit int,
			rateLimitKey string,
		) scheduler.Job {
			fetcherCalls++

			return &fakeJob{
				rateLimitKey: rateLimitKey,
			}
		},

		newScheduler: func(
			updateInterval time.Duration,
			jobs []scheduler.Job,
			limiter scheduler.RateLimiter,
		) scheduler.Scheduler {
			receivedJobs = jobs
			return &fakeSched
		},
	}

	err := g.ScheduleFeeds(rateLimiter, ctx)
	if err != nil {
		t.Fatalf("ScheduleFeeds() returned an error: %v", err)
	}

	if fetcherCalls != 2 {
		t.Errorf("fetcher calls = %d; want 2", fetcherCalls)
	}

	if len(receivedJobs) != 2 {
		t.Errorf("scheduler jobs = %d; want 2", len(receivedJobs))
	}

	if !fakeSched.started {
		t.Error("scheduler was not started")
	}

	if len(rateLimiter.setLimitCalls) != 1 {
		t.Fatalf(
			"SetLimit calls = %d; want 1",
			len(rateLimiter.setLimitCalls),
		)
	}

	call := rateLimiter.setLimitCalls[0]

	if call.key != GELBOORU_FEED_TYPE {
		t.Errorf("SetLimit key = %q; want %q", call.key, GELBOORU_FEED_TYPE)
	}

	if call.limit != 5 {
		t.Errorf("SetLimit limit = %d; want 5", call.limit)
	}
}

func TestGelbooruNotScheduledWhenNoFeeds(t *testing.T) {
	ctx := context.Background()
	rateLimiter := &fakeRateLimiter{}

	var fetcherCalls int
	var fakeSched fakeScheduler

	g := &gelbooru{
		apiKey:     "test-key",
		userId:     "user-123",
		fetchLimit: 10,
		feeds:      map[string]common.GeneralFeed{},

		newFeedFetcher: func(
			feed common.GeneralFeed,
			apiKey string,
			userID string,
			fetchLimit int,
			rateLimitKey string,
		) scheduler.Job {
			fetcherCalls++

			return &fakeJob{
				rateLimitKey: rateLimitKey,
			}
		},

		newScheduler: func(
			updateInterval time.Duration,
			jobs []scheduler.Job,
			limiter scheduler.RateLimiter,
		) scheduler.Scheduler {
			return &fakeSched
		},
	}

	err := g.ScheduleFeeds(rateLimiter, ctx)
	if err != nil {
		t.Fatalf("ScheduleFeeds() returned an error: %v", err)
	}

	if fakeSched.started {
		t.Error("scheduler was started without any feeds")
	}
}
