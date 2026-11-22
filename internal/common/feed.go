package common

type Feed interface {
	FeedTitle() string
	FeedText() string
	FeedSlug() string
	FetchPosts(apiKey string, userId string, limit int)
}
