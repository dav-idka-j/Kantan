package gelbooru

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"nihas101.de/kantan/internal/persistence"
	"nihas101.de/kantan/internal/scheduler"
)

type Gelbooru interface {
	parseFeeds(persistence persistence.Persistence) error
	ScheduleFeeds(rateLimiter scheduler.RateLimiter, ctx context.Context) error
}

type gelbooru struct {
	apiKey                string
	userId                string
	updateIntervalMinutes int
	fetchLimit            int // Number of posts to fetch from Gelbooru
	configLocation        string
	feeds                 []GelbooruFeed
	// Dependency injection
	newFeedFetcher FeedFetcherFactory
	newScheduler   scheduler.SchedulerFactory
}

func NewGelbooru(
	apiKey string,
	userId string,
	fetchLimit int,
	updateIntervalMinutes int,
	persistence persistence.Persistence,
) Gelbooru {
	gelbooru := &gelbooru{
		apiKey:                apiKey,
		userId:                userId,
		fetchLimit:            fetchLimit,
		updateIntervalMinutes: updateIntervalMinutes,
		configLocation:        "./configs/gelbooru/",

		newFeedFetcher: func(
			feed GelbooruFeed,
			apiKey string,
			userID string,
			fetchLimit int,
			rateLimitKey string,
		) scheduler.Job {
			return NewGelbooruFeedFetcher(
				feed,
				apiKey,
				userID,
				fetchLimit,
				rateLimitKey,
			)
		},
		newScheduler: func(
			updateInterval time.Duration,
			jobs []scheduler.Job,
			rateLimiter scheduler.RateLimiter,
		) scheduler.Scheduler {
			return scheduler.NewScheduler(
				updateInterval,
				jobs,
				rateLimiter,
			)
		},
	}

	feedsErr := gelbooru.parseFeeds(persistence)
	if feedsErr != nil {
		log.Printf("Failed to initialize gelbooru feeds: %v", feedsErr)
	}

	return gelbooru
}

func (g *gelbooru) parseFeeds(persistence persistence.Persistence) error {
	configLocation := g.configLocation
	entries, readDirErr := os.ReadDir(configLocation)
	if readDirErr != nil {
		return readDirErr
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		configPath := filepath.Join(configLocation, entry.Name())
		gelbooruFeed, gelbooruFeedErr := ParseGelbooruFeed(configPath, persistence)
		if gelbooruFeedErr != nil {
			log.Printf("Failed to parse gelbooru feed (%s): %v", entry.Name(), gelbooruFeedErr)
			continue
		}
		log.Printf("Parsed feed: (%s)", entry.Name())
		g.feeds = append(g.feeds, gelbooruFeed)
	}

	return nil
}

func (g *gelbooru) ScheduleFeeds(rateLimiter scheduler.RateLimiter, ctx context.Context) error {
	jobs := make([]scheduler.Job, 0, len(g.feeds))
	limitErr := rateLimiter.SetLimit(gelbooruFeedType, 5) // TODO: Check if this is the correct limit
	if limitErr != nil {
		return limitErr
	}

	for _, feed := range g.feeds {
		feedFetcher := g.newFeedFetcher(feed, g.apiKey, g.userId, g.fetchLimit, gelbooruFeedType)
		jobs = append(jobs, feedFetcher)
	}

	sched := g.newScheduler(time.Minute, jobs, rateLimiter)
	sched.Start(ctx)
	return nil
}
