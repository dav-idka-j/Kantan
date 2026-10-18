package gelbooru

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"nihas101.de/kantan/internal/common"
	"nihas101.de/kantan/internal/persistence"
	"nihas101.de/kantan/internal/scheduler"
)

type gelbooru struct {
	apiKey                string
	userId                string
	updateIntervalMinutes int
	fetchLimit            int // Number of posts to fetch from Gelbooru
	configLocation        string
	feeds                 map[string]common.GeneralFeed
	persistance           persistence.Persistence
	// Dependency injection
	newFeedFetcher common.FeedFetcherFactory
	newScheduler   scheduler.SchedulerFactory
}

func NewGelbooru(
	apiKey string,
	userId string,
	fetchLimit int,
	updateIntervalMinutes int,
	persistence persistence.Persistence,
) common.FeedSource {
	gelbooru := &gelbooru{
		apiKey:                apiKey,
		userId:                userId,
		fetchLimit:            fetchLimit,
		updateIntervalMinutes: updateIntervalMinutes,
		configLocation:        "./configs/gelbooru/",
		feeds:                 make(map[string]common.GeneralFeed),
		persistance:           persistence,

		newFeedFetcher: func(
			feed common.GeneralFeed,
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

func (g *gelbooru) SourceKey() string {
	return "gelbooru"
}

func (g *gelbooru) parseFeeds(persistence persistence.Persistence) error {
	configLocation := g.configLocation
	entries, readDirErr := os.ReadDir(configLocation)
	if readDirErr != nil {
		return readDirErr
	}

	// TODO: Maybe this should just be one file titled gelbooru.json with all this defined inside?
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
		g.feeds[gelbooruFeed.GelbooruTag] = gelbooruFeed
	}

	return nil
}

func (g *gelbooru) ScheduleFeeds(rateLimiter scheduler.RateLimiter, ctx context.Context) error {
	jobs := make([]scheduler.Job, 0, len(g.feeds))
	limitErr := rateLimiter.SetLimit(GELBOORU_FEED_TYPE, 5) // TODO: Check if this is the correct limit
	if limitErr != nil {
		return limitErr
	}

	for _, feed := range g.feeds {
		feedFetcher := g.newFeedFetcher(feed, g.apiKey, g.userId, g.fetchLimit, GELBOORU_FEED_TYPE)
		jobs = append(jobs, feedFetcher)
	}

	sched := g.newScheduler(time.Minute, jobs, rateLimiter)
	if len(jobs) > 0 {
		sched.Start(ctx)
	} else {
		log.Print("No feeds configured for Gelbooru") // TODO: Use a proper logging framework
	}
	return nil
}

func (g *gelbooru) GetFeed(feedId string) (*persistence.InternalFeed, error) {
	feed, getErr := g.persistance.GetFeed(feedId)
	if getErr != nil {
		return nil, getErr
	}
	feed.ImageUrl = "https://gelbooru.com/favicon.png"

	return feed, nil
}

func (g *gelbooru) GetPosts(feedId string) ([]persistence.FeedPost, error) {
	posts, getErr := g.persistance.GetPosts(feedId)
	if getErr != nil {
		return nil, getErr
	}

	feedPosts := make([]persistence.FeedPost, 0, len(posts))
	for _, post := range posts {
		gelbooruPost := NewGelbooruPost(post)
		feedPosts = append(feedPosts, gelbooruPost)
	}
	return feedPosts, nil
}
