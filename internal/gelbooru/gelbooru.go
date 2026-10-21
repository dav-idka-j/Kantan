package gelbooru

import (
	"context"
	"encoding/json"
	"log"
	"os"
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
	feeds                 map[string]common.Feed
	persistence           persistence.Persistence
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
		configLocation:        "./configs/gelbooru.json",
		feeds:                 make(map[string]common.Feed),
		persistence:           persistence,

		newFeedFetcher: func(
			feed common.Feed,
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

type gelbooruConfig struct {
	Feeds []gelbooruFeed `json:"feeds,omitempty"`
}

func (g *gelbooru) parseGelbooruConfig(configPath string) (*gelbooruConfig, error) {
	data, readFileErr := os.ReadFile(configPath)
	if readFileErr != nil {
		return nil, readFileErr
	}

	var gc gelbooruConfig
	unmashalErr := json.Unmarshal([]byte(data), &gc)
	if unmashalErr != nil {
		return nil, unmashalErr
	}

	return &gc, nil
}

func (g *gelbooru) initFeeds(config *gelbooruConfig, persistence persistence.Persistence) {
	for _, f := range config.Feeds {
		initFeedErr := f.InitFeed(persistence)
		if initFeedErr == nil {
			g.feeds[f.FeedSlug] = f
		} else {
			log.Printf("Failed to initiliaze feed: %v. %v", f, initFeedErr)
		}
	}
}

func (g *gelbooru) deleteStaleFeeds(config *gelbooruConfig, persistence persistence.Persistence) {
	var activefeedIds []string
	for _, f := range config.Feeds {
		activefeedIds = append(activefeedIds, f.feedId())
	}
	g.persistence.DeleteStaleFeeds(g.SourceKey(), activefeedIds)
}

func (g *gelbooru) parseFeeds(persistence persistence.Persistence) error {
	gelbooruConfig, gelbooruFeedErr := g.parseGelbooruConfig(g.configLocation)
	if gelbooruFeedErr != nil {
		log.Printf("Failed to parse gelbooru config (%s): %v", g.configLocation, gelbooruFeedErr)
		return gelbooruFeedErr
	}

	g.initFeeds(gelbooruConfig, persistence)
	g.deleteStaleFeeds(gelbooruConfig, persistence)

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
	feed, getErr := g.persistence.GetFeed(feedId)
	if getErr != nil {
		return nil, getErr
	}
	feed.ImageUrl = "https://gelbooru.com/favicon.png"

	return feed, nil
}

func (g *gelbooru) GetPosts(feedId string) ([]persistence.FeedPost, error) {
	posts, getErr := g.persistence.GetPosts(feedId)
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
