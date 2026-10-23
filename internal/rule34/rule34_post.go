package rule34

import (
	"time"

	"nihas101.de/kantan/internal/persistence"
)

type Rule34Post struct {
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

func NewRule34Post(post persistence.DatabasePost) persistence.FeedPost {
	title := title(post)
	var content string
	if post.Data[SAMPLE_URL] != "" {
		content = "<h3>" + title + "</h3><br><img src=\"" + post.Data[SAMPLE_URL] + "\" alt=\"post.Id\"><p>" + post.Data[TAGS] + "</p>"
	} else {
		content = ""
	}

	return &Rule34Post{
		id:          RULE34_FEED_TYPE + post.Id,
		title:       title,
		link:        "https://rule34.xxx/index.php?page=post&s=view&id=" + post.Id,
		description: post.Data[TAGS],
		content:     content,
		authorName:  post.Data[CREATOR_NAME] + " (" + post.Data[CREATOR_ID] + ")",
		authorEmail: "",
		created:     post.CreatedAt,
	}
}

func (r34 *Rule34Post) Id() string {
	return r34.id
}

func (r34 *Rule34Post) Title() string {
	return r34.title
}

func (r34 *Rule34Post) Link() string {
	return r34.link
}

func (r34 *Rule34Post) Description() string {
	return r34.description
}

func (r34 *Rule34Post) Content() string {
	return r34.content
}

func (r34 *Rule34Post) AuthorName() string {
	return r34.authorName
}

func (r34 *Rule34Post) AuthorEmail() string {
	return r34.authorEmail
}

func (r34 *Rule34Post) Created() time.Time {
	return r34.created
}
