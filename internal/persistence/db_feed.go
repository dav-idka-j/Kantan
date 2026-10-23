package persistence

import (
	"time"
)

type DatabaseFeed struct {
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
	ImageUrl    string // TODO: Currently always patched afterwards by the feed source
}

func NewDatabaseFeed(
	Id string,
	Title string,
	LastUpdate time.Time,
) *DatabaseFeed {
	return &DatabaseFeed{
		Id:         Id,
		Title:      Title,
		LastUpdate: LastUpdate,
		IsUpdating: false,
	}
}
