package renderedfeed

import (
	"strings"
	"testing"
	"time"

	"davidkaj.de/kantan/internal/persistence"
)

type fakeFeedPost struct {
	id          string
	title       string
	link        string
	description string
	content     string
	authorName  string
	authorEmail string
	created     time.Time
}

func (p *fakeFeedPost) Id() string          { return p.id }
func (p *fakeFeedPost) Title() string       { return p.title }
func (p *fakeFeedPost) Link() string        { return p.link }
func (p *fakeFeedPost) Description() string { return p.description }
func (p *fakeFeedPost) Content() string     { return p.content }
func (p *fakeFeedPost) AuthorName() string  { return p.authorName }
func (p *fakeFeedPost) AuthorEmail() string { return p.authorEmail }
func (p *fakeFeedPost) Created() time.Time  { return p.created }

func TestRenderedFeed(t *testing.T) {
	created := time.Date(2026, time.December, 12, 6, 0, 0, 0, time.UTC)

	feed := persistence.DatabaseFeed{
		Id:          "gelbooru:art",
		Title:       "Art Feed",
		Link:        "https://example.com/feed",
		Description: "Latest artwork",
		AuthorName:  "Kantan",
		AuthorEmail: "kantan@example.com",
		ImageUrl:    "https://example.com/logo.png",
	}

	posts := []persistence.FeedPost{
		&fakeFeedPost{
			id:          "1",
			title:       "First Post",
			link:        "https://example.com/posts/1",
			description: "Post description",
			content:     "<p>Post content</p>",
			authorName:  "Artist",
			authorEmail: "artist@example.com",
			created:     created,
		},
	}

	t.Run("renders RSS with feed and post details", func(t *testing.T) {
		rf := NewRenderedFeed(feed, posts)
		rss := rf.Rss()

		for _, want := range []string{
			"<rss",
			"Art Feed",
			"https://example.com/feed",
			"Latest artwork",
			"First Post",
			"https://example.com/posts/1",
			"Post content",
		} {
			if !strings.Contains(rss, want) {
				t.Errorf("Rss() missing %q\nGot:\n%s", want, rss)
			}
		}
	})

	t.Run("renders Atom with feed and post details", func(t *testing.T) {
		rf := NewRenderedFeed(feed, posts)
		atom := rf.Atom()

		for _, want := range []string{
			"<feed",
			"Art Feed",
			"https://example.com/feed",
			"First Post",
			"https://example.com/posts/1",
			"Post content",
		} {
			if !strings.Contains(atom, want) {
				t.Errorf("Atom() missing %q\nGot:\n%s", want, atom)
			}
		}
	})

	t.Run("renders RSS and Atom with no posts", func(t *testing.T) {
		rf := NewRenderedFeed(feed, nil)

		if rss := rf.Rss(); !strings.Contains(rss, "<rss") {
			t.Errorf("Rss() with no posts did not contain <rss: %s", rss)
		}
		if atom := rf.Atom(); !strings.Contains(atom, "<feed") {
			t.Errorf("Atom() with no posts did not contain <feed: %s", atom)
		}
	})
}
