package gelbooru

import (
	"context"
	"log"

	"nihas101.de/kantan/internal/scheduler"
)

// TODO: Add tests

// For dependency injection
type FeedFetcherFactory func(
	feed GelbooruFeed,
	apiKey string,
	userID string,
	fetchLimit int,
	rateLimitKey string,
) scheduler.Job

type GelbooruFeedFetcher interface {
	Run(ctx context.Context)
	RateLimitKey() string
}

type gelbooruFeedFetcher struct {
	feed         GelbooruFeed
	apiKey       string
	userId       string
	fetchLimit   int
	rateLimitKey string
}

func NewGelbooruFeedFetcher(
	feed GelbooruFeed,
	apiKey string,
	userId string,
	fetchLimit int,
	rateLimitKey string,
) GelbooruFeedFetcher {
	return &gelbooruFeedFetcher{
		feed:         feed,
		apiKey:       apiKey,
		userId:       userId,
		fetchLimit:   fetchLimit,
		rateLimitKey: rateLimitKey,
	}
}

func (g *gelbooruFeedFetcher) Run(ctx context.Context) {
	// TODO: Propagate the context to the request call
	log.Printf("Triggered fetch")
	g.feed.FetchGelbooruPosts(g.apiKey, g.userId, g.fetchLimit)
}

func (g *gelbooruFeedFetcher) RateLimitKey() string {
	return g.rateLimitKey
}
