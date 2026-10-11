package persistence

import "time"

type DatabasePost struct {
	Id        string
	FeedId    string // Foreign key to feed
	CreatedAt time.Time
	Data      map[string]string
}

func NewDatabasePost(
	id string,
	feedId string,
	createdAt time.Time,
	data map[string]string,
) *DatabasePost {
	return &DatabasePost{
		Id:        id,
		FeedId:    feedId,
		CreatedAt: createdAt,
		Data:      data,
	}
}

// TODO: Implement for every source to map data -> the fields
type FeedPost interface {
	Title() string
	Link() string
	Description() string
	Content() string
	AuthorName() string
	AuthorEmail() string
	Created() time.Time
}
