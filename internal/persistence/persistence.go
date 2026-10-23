package persistence

type Persistence interface {
	Create(feed DatabaseFeed) error
	Delete(feed DatabaseFeed) error
	DeleteStaleFeeds(sourceKey string, activeFeedIds []string) error
	Persist(post DatabasePost) error
	GetFeed(feedId string) (*DatabaseFeed, error)
	GetPosts(feedId string) ([]DatabasePost, error)
	Close()
}
