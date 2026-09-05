package persistence

type Persistence interface {
	Create(feed Feed)
	Delete(feed Feed)
	Persist(post Post)
	Close()
}
