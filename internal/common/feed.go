package common

type GeneralFeed interface {
	FetchPosts(apiKey string, userId string, limit int)
}
