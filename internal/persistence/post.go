package persistence

import "time"

type Post struct {
	Id        string // PostId for gelbooru
	FeedId    string // ArtistId for gelbooru (Foreign key to feed)
	CreatedAt time.Time
	Data      map[string]string
}
