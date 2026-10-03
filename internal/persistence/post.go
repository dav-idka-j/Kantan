package persistence

import "time"

type InternalPost struct {
	Id        string // PostId for gelbooru
	FeedId    string // ArtistId for gelbooru (Foreign key to feed)
	CreatedAt time.Time
	Data      map[string]string
}

func NewInternalPost(
	id string,
	feedId string,
	createdAt time.Time,
	data map[string]string,
) *InternalPost {
	return &InternalPost{
		Id:        id,
		FeedId:    feedId,
		CreatedAt: createdAt,
		Data:      data,
	}
}

// TODO: Implement for every source to map data -> the fields
type Post interface {
	Title() string
	Link() string
	Description() string
	AuthorName() string
	AuthorEmail() string
	Created() time.Time
}
