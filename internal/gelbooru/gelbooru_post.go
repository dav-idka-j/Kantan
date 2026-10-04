package gelbooru

import (
	"time"

	"nihas101.de/kantan/internal/persistence"
)

type GelbooruPost struct {
	// TODO
}

func NewGelbooruPost(post persistence.DatabasePost) persistence.FeedPost {
	return &GelbooruPost{}
}

func (gp *GelbooruPost) Title() string {
	return "" // TODO
}

func (gp *GelbooruPost) Link() string {
	return "" // TODO
}

func (gp *GelbooruPost) Description() string {
	return "" // TODO
}

func (gp *GelbooruPost) AuthorName() string {
	return "" // TODO
}

func (gp *GelbooruPost) AuthorEmail() string {
	return "" // TODO
}

func (gp *GelbooruPost) Created() time.Time {
	return time.Now() // TODO
}
