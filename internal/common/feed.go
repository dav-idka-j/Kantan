package common

type Feed interface {
	FetchPosts(apiKey string, userId string, limit int)
}
