package gelbooru

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"davidkaj.de/kantan/internal/common"
	"davidkaj.de/kantan/internal/persistence"
	"davidkaj.de/kantan/internal/scheduler"
)

type gelbooru struct {
	apiKey         string
	userId         string
	updateInterval time.Duration // TODO: Unused?
	fetchLimit     int           // Number of posts to fetch from Gelbooru
	feeds          map[string]common.Feed
	persistence    persistence.Persistence
	configReader   common.ConfigReader
	newFeedFetcher common.FeedFetcherFactory
	newScheduler   scheduler.SchedulerFactory
}

func NewGelbooru(
	apiKey string,
	userId string,
	fetchLimit int,
	updateInterval time.Duration,
	persistence persistence.Persistence,
) common.FeedSource {
	return NewGelbooruWithConfigReader(
		apiKey,
		userId,
		fetchLimit,
		updateInterval,
		persistence,
		common.NewFileConfigReader("./configs/gelbooru.json"),
	)
}

func NewGelbooruWithConfigReader(
	apiKey string,
	userId string,
	fetchLimit int,
	updateInterval time.Duration,
	persistence persistence.Persistence,
	configReader common.ConfigReader,
) common.FeedSource {
	gelbooru := &gelbooru{
		apiKey:         apiKey,
		userId:         userId,
		fetchLimit:     fetchLimit,
		updateInterval: updateInterval,
		feeds:          make(map[string]common.Feed),
		persistence:    persistence,
		configReader:   configReader,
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

func (g *gelbooru) parseGelbooruConfig(data []byte) (*gelbooruConfig, error) {
	var gc gelbooruConfig
	unmarshalErr := json.Unmarshal(data, &gc)
	if unmarshalErr != nil {
		return nil, unmarshalErr
	}

	return &gc, nil
}

func (g *gelbooru) initFeeds(config *gelbooruConfig, persistence persistence.Persistence) {
	cb := common.NewCB[*GelbooruResponse]("gelbooru")
	for _, f := range config.Feeds {
		initFeedErr := f.InitFeed(persistence, cb, &gelbooruRequestFactory{})
		if initFeedErr == nil {
			g.feeds[f.Slug] = f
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
	data, readErr := g.configReader.ReadConfig()
	if readErr != nil {
		log.Printf("Failed to read gelbooru config: %v", readErr)
		return readErr
	}

	gelbooruConfig, gelbooruFeedErr := g.parseGelbooruConfig(data)
	if gelbooruFeedErr != nil {
		log.Printf("Failed to parse gelbooru config: %v", gelbooruFeedErr)
		return gelbooruFeedErr
	}

	g.initFeeds(gelbooruConfig, persistence)
	g.deleteStaleFeeds(gelbooruConfig, persistence)

	return nil
}

func (g *gelbooru) ScheduleFeeds(rateLimiter scheduler.RateLimiter, ctx context.Context) error {
	jobs := make([]scheduler.Job, 0, len(g.feeds))
	limitErr := rateLimiter.SetLimit(GELBOORU_FEED_TYPE, 2) // TODO: Make this configurable in gelbooru.json
	if limitErr != nil {
		return limitErr
	}

	for _, feed := range g.feeds {
		feedFetcher := g.newFeedFetcher(feed, g.apiKey, g.userId, g.fetchLimit, GELBOORU_FEED_TYPE)
		jobs = append(jobs, feedFetcher)
	}

	sched := g.newScheduler(g.updateInterval, jobs, rateLimiter)
	if len(jobs) > 0 {
		sched.Start(ctx)
	} else {
		log.Print("No feeds configured for Gelbooru") // TODO: Use a proper logging framework
	}
	return nil
}

func (g *gelbooru) GetFeeds() []common.Feed {
	var feeds []common.Feed
	for _, feed := range g.feeds {
		feeds = append(feeds, feed)
	}
	return feeds
}

func (g *gelbooru) GetFeed(feedId string) (*persistence.DatabaseFeed, error) {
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
