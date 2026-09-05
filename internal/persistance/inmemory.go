package persistance

type InMemory struct {
	cacheSize int
}

func NewInMemory(cacheSize int) *InMemory {
	return &InMemory{
		cacheSize: cacheSize,
	}
}

func (inMemory InMemory) persist() {
	// TODO: ...
}
