package persistence

type Persistence interface {
	Create(feed InternalFeed) error
	Delete(feed InternalFeed) error
	Persist(post internalPost) error
	GetLatestPosts(feedId string, limit int) ([]internalPost, error)
	Close()
}
