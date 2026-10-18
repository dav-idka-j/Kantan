package gelbooru

import (
	"context"
	"log"

	"nihas101.de/kantan/internal/common"
)

// TODO: Add tests

// TODO: Extract to commons
type GelbooruFeedFetcher interface {
	Run(ctx context.Context)
	RateLimitKey() string
}

type gelbooruFeedFetcher struct {
	feed         common.GeneralFeed
	apiKey       string
	userId       string
	fetchLimit   int
	rateLimitKey string
}

func NewGelbooruFeedFetcher(
	feed common.GeneralFeed,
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
	g.feed.FetchPosts(g.apiKey, g.userId, g.fetchLimit)
}

func (g *gelbooruFeedFetcher) RateLimitKey() string {
	return g.rateLimitKey
}
