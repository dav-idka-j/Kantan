package gelbooru

import (
	"time"

	"nihas101.de/kantan/internal/persistence"
)

type GelbooruPost struct {
	title       string
	link        string
	description string
	authorName  string
	authorEmail string
	created     time.Time
}

func title(post persistence.DatabasePost) string {
	if post.Data[TITLE] != "" {
		return post.Data[TITLE]
	} else {
		return post.Id
	}
}

func NewGelbooruPost(post persistence.DatabasePost) persistence.FeedPost {
	return &GelbooruPost{
		title:       title(post),
		link:        "https://gelbooru.com/index.php?page=post&s=view&id=" + post.Id,
		description: post.Data[TAGS],
		authorName:  post.Data[CREATOR_NAME] + " (" + post.Data[CREATOR_ID] + ")",
		authorEmail: "",
		created:     post.CreatedAt,
	}
}

func (gp *GelbooruPost) Title() string {
	return gp.title
}

func (gp *GelbooruPost) Link() string {
	return gp.link
}

func (gp *GelbooruPost) Description() string {
	return gp.description
}

func (gp *GelbooruPost) AuthorName() string {
	return gp.authorName
}

func (gp *GelbooruPost) AuthorEmail() string {
	return gp.authorEmail
}

func (gp *GelbooruPost) Created() time.Time {
	return gp.created
}
