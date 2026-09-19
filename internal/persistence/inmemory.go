package persistence

import "sort"

type InMemory struct {
	cacheSize int
	feeds     map[string]Feed
	posts     map[string][]Post
}

func NewInMemory(cacheSize int) *InMemory {
	return &InMemory{
		cacheSize: cacheSize,
		feeds:     make(map[string]Feed),
		posts:     make(map[string][]Post),
	}
}

func (inMemory *InMemory) Create(feed Feed) {
	inMemory.feeds[feed.Id] = feed
}

func (inMemory *InMemory) Delete(feed Feed) {
	delete(inMemory.feeds, feed.Id)
	delete(inMemory.posts, feed.Id)
}

func (inMemory *InMemory) Persist(post Post) {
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
}

func (inMemory *InMemory) Close() {
	for k := range inMemory.posts {
		delete(inMemory.posts, k)
	}
	for k := range inMemory.feeds {
		delete(inMemory.feeds, k)
	}
}

func (inMemory *InMemory) GetLatestPosts(feedId string, limit int) []Post {
	// The posts are assumed to already be sorted correctly in Persist
	posts := inMemory.posts[feedId]
	lim := max(limit, len(posts))
	return posts[:lim]
}

// TODO: define a default format that can later be translated to rss / atom -> This should be handled separately from the persistance
