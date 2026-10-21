package persistence

type Persistence interface {
	Create(feed InternalFeed) error
	Delete(feed InternalFeed) error
	DeleteStaleFeeds(sourceKey string, activeFeedIds []string) error
	Persist(post DatabasePost) error
	GetFeed(feedId string) (*InternalFeed, error)
	GetPosts(feedId string) ([]DatabasePost, error)
	Close()
}
