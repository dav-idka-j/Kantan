package gelbooru

import (
	"context"
	"log"
)

type GelbooruFeedFetcher struct {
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
) *GelbooruFeedFetcher {
	return &GelbooruFeedFetcher{
		feed:         feed,
		apiKey:       apiKey,
		userId:       userId,
		fetchLimit:   fetchLimit,
		rateLimitKey: rateLimitKey,
	}
}

func (g *GelbooruFeedFetcher) Run(ctx context.Context) {
	// TODO: Propagate the context to the request call
	log.Printf("Triggered fetch")
	g.feed.fetchGelbooruPosts(g.apiKey, g.userId, g.fetchLimit)
}

func (g *GelbooruFeedFetcher) RateLimitKey() string {
	return g.rateLimitKey
}
