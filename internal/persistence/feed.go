package persistence

import "time"

type InternalFeed struct {
	Id         string // feed prefix + unique id within the feed
	LastUpdate time.Time
	IsUpdating bool
	// TODO: Use interface like for post?
	Title       string
	Link        string
	Description string
	AuthorName  string
	AuthorEmail string
	Created     time.Time
}

func NewInternalFeed(Id string, Title string, LastUpdate time.Time) *InternalFeed {
	return &InternalFeed{
		Id:         Id,
		Title:      Title,
		LastUpdate: LastUpdate,
		IsUpdating: false,
	}
}
