package gelbooru

import (
	"context"
	"testing"
	"time"

	"nihas101.de/kantan/internal/common"
	"nihas101.de/kantan/internal/scheduler"
	"nihas101.de/kantan/internal/testutil"
)

func TestGelbooruScheduleFeeds(t *testing.T) {
	ctx := context.Background()
	rateLimiter := &testutil.FakeRateLimiter{}

	var fetcherCalls int
	var receivedJobs []scheduler.Job
	var fakeSched testutil.FakeScheduler

	g := &gelbooru{
		apiKey:     "test-key",
		userId:     "user-123",
		fetchLimit: 10,
		feeds: map[string]common.Feed{
			"1": &gelbooruFeed{},
			"2": &gelbooruFeed{},
		},

		newFeedFetcher: func(
			feed common.Feed,
			apiKey string,
			userID string,
			fetchLimit int,
			rateLimitKey string,
		) scheduler.Job {
			fetcherCalls++

			return &testutil.FakeJob{
				RateLimitKeyValue: rateLimitKey,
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

	if !fakeSched.Started {
		t.Error("scheduler was not started")
	}

	if len(rateLimiter.SetLimitCalls) != 1 {
		t.Fatalf(
			"SetLimit calls = %d; want 1",
			len(rateLimiter.SetLimitCalls),
		)
	}

	call := rateLimiter.SetLimitCalls[0]

	if call.Key != GELBOORU_FEED_TYPE {
		t.Errorf("SetLimit key = %q; want %q", call.Key, GELBOORU_FEED_TYPE)
	}

	if call.Limit != 5 {
		t.Errorf("SetLimit limit = %d; want 5", call.Limit)
	}
}

func TestGelbooruNotScheduledWhenNoFeeds(t *testing.T) {
	ctx := context.Background()
	rateLimiter := &testutil.FakeRateLimiter{}

	var fetcherCalls int
	var fakeSched testutil.FakeScheduler

	g := &gelbooru{
		apiKey:     "test-key",
		userId:     "user-123",
		fetchLimit: 10,
		feeds:      map[string]common.Feed{},

		newFeedFetcher: func(
			feed common.Feed,
			apiKey string,
			userID string,
			fetchLimit int,
			rateLimitKey string,
		) scheduler.Job {
			fetcherCalls++

			return &testutil.FakeJob{
				RateLimitKeyValue: rateLimitKey,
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

	if fakeSched.Started {
		t.Error("scheduler was started without any feeds")
	}
}
