package persistence

import "time"

type Feed struct {
	Id         string // ArtistId for gelbooru
	LastUpdate time.Time
	IsUpdating bool
}
