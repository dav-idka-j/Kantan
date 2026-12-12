package rule34

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"davidkaj.de/kantan/internal/common"
	"davidkaj.de/kantan/internal/persistence"
	"davidkaj.de/kantan/internal/scheduler"
)

type rule34 struct {
	apiKey         string
	userId         string
	updateInterval time.Duration // TODO: Unused?
	fetchLimit     int           // Number of posts to fetch from Rule34
	feeds          map[string]common.Feed
	persistence    persistence.Persistence
	configReader   common.ConfigReader
	newFeedFetcher common.FeedFetcherFactory
	newScheduler   scheduler.SchedulerFactory
}

func NewRule34(
	apiKey string,
	userId string,
	fetchLimit int,
	updateIntervalMinutes time.Duration,
	persistence persistence.Persistence,
) common.FeedSource {
	return NewRule34WithConfigReader(
		apiKey,
		userId,
		fetchLimit,
		updateIntervalMinutes,
		persistence,
		common.NewFileConfigReader("./configs/rule34.json"),
	)
}

func NewRule34WithConfigReader(
	apiKey string,
	userId string,
	fetchLimit int,
	updateIntervalMinutes time.Duration,
	persistence persistence.Persistence,
	configReader common.ConfigReader,
) common.FeedSource {
	r34 := &rule34{
		apiKey:         apiKey,
		userId:         userId,
		fetchLimit:     fetchLimit,
		updateInterval: updateIntervalMinutes,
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
			return NewRule34FeedFetcher(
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

	feedsErr := r34.parseFeeds(persistence)
	if feedsErr != nil {
		log.Printf("Failed to initialize Rule34 feeds: %v", feedsErr)
	}

	return r34
}

func (r34 *rule34) SourceKey() string {
	return "rule34"
}

type rule34Config struct {
	Feeds []rule34Feed `json:"feeds,omitempty"`
}

func (r34 *rule34) parseRule34Config(data []byte) (*rule34Config, error) {
	var r34c rule34Config
	unmarshalErr := json.Unmarshal(data, &r34c)
	if unmarshalErr != nil {
		return nil, unmarshalErr
	}

	return &r34c, nil
}

func (r34 *rule34) initFeeds(config *rule34Config, persistence persistence.Persistence) {
	cb := common.NewCB[*Rule34Response]("rule34")
	for _, f := range config.Feeds {
		initFeedErr := f.InitFeed(persistence, cb, &rule34RequestFactory{})
		if initFeedErr == nil {
			r34.feeds[f.Slug] = f
		} else {
			log.Printf("Failed to initiliaze feed: %v. %v", f, initFeedErr)
		}
	}
}

func (r34 *rule34) deleteStaleFeeds(config *rule34Config, persistence persistence.Persistence) {
	var activefeedIds []string
	for _, f := range config.Feeds {
		activefeedIds = append(activefeedIds, f.feedId())
	}
	r34.persistence.DeleteStaleFeeds(r34.SourceKey(), activefeedIds)
}

func (r34 *rule34) parseFeeds(persistence persistence.Persistence) error {
	data, readErr := r34.configReader.ReadConfig()
	if readErr != nil {
		log.Printf("Failed to read Rule34 config: %v", readErr)
		return readErr
	}

	rule34Config, r34FeedErr := r34.parseRule34Config(data)
	if r34FeedErr != nil {
		log.Printf("Failed to parse Rule34 config: %v", r34FeedErr)
		return r34FeedErr
	}

	r34.initFeeds(rule34Config, persistence)
	r34.deleteStaleFeeds(rule34Config, persistence)

	return nil
}

func (r34 *rule34) ScheduleFeeds(rateLimiter scheduler.RateLimiter, ctx context.Context) error {
	jobs := make([]scheduler.Job, 0, len(r34.feeds))
	limitErr := rateLimiter.SetLimit(RULE34_FEED_TYPE, 2) // TODO: Make this configurable in rule34.json
	if limitErr != nil {
		return limitErr
	}

	for _, feed := range r34.feeds {
		feedFetcher := r34.newFeedFetcher(feed, r34.apiKey, r34.userId, r34.fetchLimit, RULE34_FEED_TYPE)
		jobs = append(jobs, feedFetcher)
	}

	sched := r34.newScheduler(r34.updateInterval, jobs, rateLimiter)
	if len(jobs) > 0 {
		sched.Start(ctx)
	} else {
		log.Print("No feeds configured for Rule34") // TODO: Use a proper logging framework
	}
	return nil
}

func (r34 *rule34) GetFeeds() []common.Feed {
	var feeds []common.Feed
	for _, feed := range r34.feeds {
		feeds = append(feeds, feed)
	}
	return feeds
}

func (r34 *rule34) GetFeed(feedId string) (*persistence.DatabaseFeed, error) {
	feed, getErr := r34.persistence.GetFeed(feedId)
	if getErr != nil {
		return nil, getErr
	}
	feed.ImageUrl = "https://rule34.xxx/favicon.png"

	return feed, nil
}

func (r34 *rule34) GetPosts(feedId string) ([]persistence.FeedPost, error) {
	posts, getErr := r34.persistence.GetPosts(feedId)
	if getErr != nil {
		return nil, getErr
	}

	feedPosts := make([]persistence.FeedPost, 0, len(posts))
	for _, post := range posts {
		r34Post := NewRule34Post(post)
		feedPosts = append(feedPosts, r34Post)
	}
	return feedPosts, nil
}
