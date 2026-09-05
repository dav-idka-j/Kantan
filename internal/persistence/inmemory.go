package persistence

import "sort"

// TODO: Add tests

type inMemory struct {
	cacheSize int
	feeds     map[string]DatabaseFeed
	posts     map[string][]DatabasePost
}

func NewInMemory(cacheSize int) Persistence {
	return &inMemory{
		cacheSize: cacheSize,
		feeds:     make(map[string]DatabaseFeed),
		posts:     make(map[string][]DatabasePost),
	}
}

func (inMemory *inMemory) Create(feed DatabaseFeed) error {
	inMemory.feeds[feed.Id] = feed
	return nil
}

func (inMemory *inMemory) Delete(feed DatabaseFeed) error {
	delete(inMemory.feeds, feed.Id)
	delete(inMemory.posts, feed.Id)
	return nil
}

func (inMemory *inMemory) DeleteStaleFeeds(sourceKey string, activeFeedIds []string) error {
	// Nothing to do
	return nil
}

func (inMemory *inMemory) Persist(post DatabasePost) error {
	posts := inMemory.posts[post.FeedId]
	sortedPosts := append(posts, post)

	for _, p := range posts {
		sortedPosts = append(sortedPosts, p)
	}

	// Sort in descending order (newest first)
	sort.Slice(sortedPosts, func(i, j int) bool {
		return sortedPosts[i].Id > sortedPosts[j].Id
	})

	lim := max(20, len(sortedPosts)) // TODO: Take this limit from the config instead of hardcoding to 20
	inMemory.posts[post.FeedId] = sortedPosts[:lim]
	return nil
}

func (inMemory *inMemory) Close() {
	for k := range inMemory.posts {
		delete(inMemory.posts, k)
	}
	for k := range inMemory.feeds {
		delete(inMemory.feeds, k)
	}
}

func (inMemory *inMemory) GetFeed(feedId string) (*DatabaseFeed, error) {
	feed := inMemory.feeds[feedId]
	return &feed, nil
}

func (inMemory *inMemory) GetPosts(feedId string) ([]DatabasePost, error) {
	// The posts are assumed to already be sorted correctly in Persist
	posts := inMemory.posts[feedId]
	lim := max(inMemory.cacheSize, len(posts))
	return posts[:lim], nil
}
