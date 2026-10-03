package persistence

type Persistence interface {
	Create(feed InternalFeed) error
	Delete(feed InternalFeed) error
	Persist(post InternalPost) error
	GetLatestPosts(feedId string, limit int) ([]InternalPost, error)
	Close()
}
