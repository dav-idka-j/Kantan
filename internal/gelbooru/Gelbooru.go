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

type Gelbooru struct {
	apiKey                string
	userId                string
	updateIntervalMinutes int
	fetchLimit            int // Number of posts to fetch from Gelbooru
	configLocation        string
	feeds                 []GelbooruFeed
}

func NewGelbooru(
	apiKey string,
	userId string,
	fetchLimit int,
	updateIntervalMinutes int,
	persistence persistence.Persistence,
) *Gelbooru {
	gelbooru := &Gelbooru{
		apiKey:                apiKey,
		userId:                userId,
		fetchLimit:            fetchLimit,
		updateIntervalMinutes: updateIntervalMinutes,
		configLocation:        "./configs/gelbooru/",
	}

	feedsErr := gelbooru.parseFeeds(persistence)
	if feedsErr != nil {
		log.Printf("Failed to initialize gelbooru feeds: %v", feedsErr)
	}

	return gelbooru
}

func (g *Gelbooru) parseFeeds(persistence persistence.Persistence) error {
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
		g.feeds = append(g.feeds, *gelbooruFeed)
	}

	return nil
}

func (g *Gelbooru) ScheduleFeeds(rateLimiter *scheduler.RateLimiter, ctx context.Context) error {
	// TODO: Run all the updates

	rateLimitKey := "gelbooru.com"
	jobs := make([]scheduler.Job, 0, len(g.feeds))
	limitErr := rateLimiter.SetLimit(rateLimitKey, 5) // TODO: Check if this is the correct limit
	if limitErr != nil {
		return limitErr
	}

	for _, feed := range g.feeds {
		feedFetcher := NewGelbooruFeedFetcher(feed, g.apiKey, g.userId, g.fetchLimit, rateLimitKey)
		jobs = append(jobs, feedFetcher)
	}

	sched := scheduler.NewScheduler(time.Minute*10, jobs, rateLimiter)
	sched.Start(ctx)

	//for _, feed := range gelbooru.feeds {
	//	feed.fetchGelbooruPosts(gelbooru.apiKey, gelbooru.userId, gelbooru.fetchLimit)
	//}
	return nil
}
