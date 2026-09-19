package persistence

type Persistence interface {
	Create(feed Feed)
	Delete(feed Feed)
	Persist(post Post)
	GetLatestPosts(feedId string, limit int) []Post
	Close()
}
