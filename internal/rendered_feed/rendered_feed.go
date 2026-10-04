package renderedfeed

import (
	"log"
	"time"

	"github.com/gorilla/feeds"
	"nihas101.de/kantan/internal/persistence"
)

// TODO: Add tests

type RenderedFeed interface {
	rss() string
	atom() string
}

type renderedFeed struct {
	feed *feeds.Feed
}

func NewRenderedFeed(feed persistence.InternalFeed, posts []persistence.Post) RenderedFeed {
	now := time.Now()
	f := &feeds.Feed{
		Title:       feed.Title,
		Link:        &feeds.Link{Href: feed.Link},                                  // TODO. e.g. "http://jmoiron.net/blog"
		Description: feed.Description,                                              // TODO
		Author:      &feeds.Author{Name: feed.AuthorName, Email: feed.AuthorEmail}, // TODO
		Created:     now,                                                           // TODO? What are the semantics of this field
	}

	for _, post := range posts {
		item := &feeds.Item{
			Title:       post.Title(),
			Link:        &feeds.Link{Href: post.Link()},
			Description: post.Description(),
			Author:      &feeds.Author{Name: post.AuthorName(), Email: post.AuthorEmail()},
			Created:     post.Created(),
		}
		f.Items = append(f.Items, item)
	}

	return &renderedFeed{
		feed: f,
	}
}

func (rf *renderedFeed) rss() string {
	rss, err := rf.feed.ToRss()
	if err != nil {
		log.Fatal(err)
	}
	return rss
}

func (rf renderedFeed) atom() string {
	atom, err := rf.feed.ToAtom()
	if err != nil {
		log.Fatal(err)
	}
	return atom
}
