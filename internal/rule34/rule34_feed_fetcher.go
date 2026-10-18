package rule34

import (
	"context"
	"log"

	"nihas101.de/kantan/internal/common"
)

// TODO: Add tests

// TODO: Can be extrected to commons
type Rule34FeedFetcher interface {
	Run(ctx context.Context)
	RateLimitKey() string
}

type rule34FeedFetcher struct {
	feed         common.GeneralFeed
	apiKey       string
	userId       string
	fetchLimit   int
	rateLimitKey string
}

func NewRule34FeedFetcher(
	feed common.GeneralFeed,
	apiKey string,
	userId string,
	fetchLimit int,
	rateLimitKey string,
) Rule34FeedFetcher {
	return &rule34FeedFetcher{
		feed:         feed,
		apiKey:       apiKey,
		userId:       userId,
		fetchLimit:   fetchLimit,
		rateLimitKey: rateLimitKey,
	}
}

func (r34ff *rule34FeedFetcher) Run(ctx context.Context) {
	// TODO: Propagate the context to the request call
	log.Printf("Triggered fetch")
	r34ff.feed.FetchPosts(r34ff.apiKey, r34ff.userId, r34ff.fetchLimit)
}

func (r34ff *rule34FeedFetcher) RateLimitKey() string {
	return r34ff.rateLimitKey
}
