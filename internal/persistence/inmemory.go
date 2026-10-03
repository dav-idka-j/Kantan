package persistence

import "sort"

type InMemory struct {
	cacheSize int
	feeds     map[string]InternalFeed
	posts     map[string][]InternalPost
}

func NewInMemory(cacheSize int) *InMemory {
	return &InMemory{
		cacheSize: cacheSize,
		feeds:     make(map[string]InternalFeed),
		posts:     make(map[string][]InternalPost),
	}
}

func (inMemory *InMemory) Create(feed InternalFeed) error {
	inMemory.feeds[feed.Id] = feed
	return nil
}

func (inMemory *InMemory) Delete(feed InternalFeed) error {
	delete(inMemory.feeds, feed.Id)
	delete(inMemory.posts, feed.Id)
	return nil
}

func (inMemory *InMemory) Persist(post InternalPost) error {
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

func (inMemory *InMemory) Close() {
	for k := range inMemory.posts {
		delete(inMemory.posts, k)
	}
	for k := range inMemory.feeds {
		delete(inMemory.feeds, k)
	}
}

func (inMemory *InMemory) GetLatestPosts(feedId string, limit int) ([]InternalPost, error) {
	// The posts are assumed to already be sorted correctly in Persist
	posts := inMemory.posts[feedId]
	lim := max(limit, len(posts))
	return posts[:lim], nil
}

// TODO: define a default format that can later be translated to rss / atom -> This should be handled separately from the persistance
