package rule34

import (
	"context"
	"testing"
)

type fakeFeed struct {
	fetchCalls []fetchPostsCall
}

type fetchPostsCall struct {
	apiKey string
	userId string
	limit  int
}

func (f *fakeFeed) FeedTitle() string { return "Fake Title" }
func (f *fakeFeed) FeedText() string  { return "Fake Text" }
func (f *fakeFeed) FeedSlug() string  { return "fake-slug" }
func (f *fakeFeed) FetchPosts(apiKey string, userId string, limit int) {
	f.fetchCalls = append(f.fetchCalls, fetchPostsCall{
		apiKey: apiKey,
		userId: userId,
		limit:  limit,
	})
}

func TestRule34FeedFetcher_RateLimitKey(t *testing.T) {
	fetcher := NewRule34FeedFetcher(&fakeFeed{}, "api-key", "user-id", 10, RULE34_FEED_TYPE)

	if got := fetcher.RateLimitKey(); got != RULE34_FEED_TYPE {
		t.Errorf("RateLimitKey() = %q; want %q", got, RULE34_FEED_TYPE)
	}
}

func TestRule34FeedFetcher_Run(t *testing.T) {
	feed := &fakeFeed{}
	fetcher := NewRule34FeedFetcher(feed, "my-api-key", "my-user-id", 25, RULE34_FEED_TYPE)

	fetcher.Run(context.Background())

	if len(feed.fetchCalls) != 1 {
		t.Fatalf("FetchPosts calls = %d; want 1", len(feed.fetchCalls))
	}
	call := feed.fetchCalls[0]
	if call.apiKey != "my-api-key" {
		t.Errorf("apiKey = %q; want %q", call.apiKey, "my-api-key")
	}
	if call.userId != "my-user-id" {
		t.Errorf("userId = %q; want %q", call.userId, "my-user-id")
	}
	if call.limit != 25 {
		t.Errorf("limit = %d; want 25", call.limit)
	}
}
