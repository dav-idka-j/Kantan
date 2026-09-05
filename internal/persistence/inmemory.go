package persistence

type InMemory struct {
	cacheSize int
}

func NewInMemory(cacheSize int) *InMemory {
	return &InMemory{
		cacheSize: cacheSize,
	}
}

func (inMemory *InMemory) Create(feed Feed) {
	// TODO: ...
}

func (inMemory *InMemory) Delete(feed Feed) {
	// TODO: ...
}

func (inMemory *InMemory) Persist(post Post) {
	// TODO: ...
}

func (inMemory *InMemory) Close() {
	// Nothing to do
}

// TODO: define a default format that can later be translated to rss / atom
