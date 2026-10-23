package gelbooru

import (
	"time"

	"nihas101.de/kantan/internal/persistence"
)

type GelbooruPost struct {
	id          string
	title       string
	link        string
	description string
	content     string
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
	title := title(post)
	var content string
	if post.Data[SAMPLE_URL] != "" {
		content = "<h3>" + title + "</h3><br><img src=\"" + post.Data[SAMPLE_URL] + "\" alt=\"post.Id\"><p>" + post.Data[TAGS] + "</p>"
	} else {
		content = ""
	}

	return &GelbooruPost{
		id:          GELBOORU_FEED_TYPE + post.Id,
		title:       title,
		link:        "https://gelbooru.com/index.php?page=post&s=view&id=" + post.Id,
		description: post.Data[TAGS],
		content:     content,
		authorName:  post.Data[CREATOR_NAME] + " (" + post.Data[CREATOR_ID] + ")",
		authorEmail: "",
		created:     post.CreatedAt,
	}
}

func (gp *GelbooruPost) Id() string {
	return gp.id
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

func (gp *GelbooruPost) Content() string {
	return gp.content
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
