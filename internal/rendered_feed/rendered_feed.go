package renderedfeed

import (
	"log"
	"time"

	"github.com/gorilla/feeds"
	"nihas101.de/kantan/internal/persistence"
)

// TODO: Add tests

type RenderedFeed interface {
	Rss() string
	Atom() string
}

type renderedFeed struct {
	feed *feeds.Feed
}

func NewRenderedFeed(feed persistence.DatabaseFeed, posts []persistence.FeedPost) RenderedFeed {
	now := time.Now()
	f := &feeds.Feed{
		Title:       feed.Title,
		Link:        &feeds.Link{Href: feed.Link},                                  // TODO. e.g. "http://jmoiron.net/blog"
		Description: feed.Description,                                              // TODO
		Author:      &feeds.Author{Name: feed.AuthorName, Email: feed.AuthorEmail}, // TODO
		Created:     now,                                                           // TODO? What are the semantics of this field
		Image: &feeds.Image{
			Url:   feed.ImageUrl,
			Title: feed.Title + " Logo",
			Link:  feed.Link,
		},
	}

	for _, post := range posts {
		item := &feeds.Item{
			// TODO: Id
			Content:     post.Content(),
			Title:       post.Title(),
			Link:        &feeds.Link{Href: post.Link()},
			Description: post.Description(),
			Author:      &feeds.Author{Name: post.AuthorName(), Email: post.AuthorEmail()},
			Created:     post.Created(),
			Updated:     post.Created(),
		}
		f.Items = append(f.Items, item)
	}

	return &renderedFeed{
		feed: f,
	}
}

func (rf *renderedFeed) Rss() string {
	rss, err := rf.feed.ToRss()
	if err != nil {
		// TODO: Don't die here, handle this more gracefully
		log.Fatal(err)
	}
	return rss
}

func (rf renderedFeed) Atom() string {
	atom, err := rf.feed.ToAtom()
	if err != nil {
		// TODO: Don't die here, handle this more gracefully
		log.Fatal(err)
	}
	return atom
}
