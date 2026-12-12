package server

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"testing"

	"davidkaj.de/kantan/internal/common"
	persist "davidkaj.de/kantan/internal/persistence"
	"davidkaj.de/kantan/internal/scheduler"
)

type fakeFeed struct {
	title string
	text  string
	slug  string
}

func (f *fakeFeed) FeedTitle() string                              { return f.title }
func (f *fakeFeed) FeedText() string                               { return f.text }
func (f *fakeFeed) FeedSlug() string                               { return f.slug }
func (f *fakeFeed) FetchPosts(apiKey, userId string, limit int)    {}

type fakeFeedSource struct {
	key   string
	feeds []common.Feed
}

func (s *fakeFeedSource) SourceKey() string                                            { return s.key }
func (s *fakeFeedSource) GetFeeds() []common.Feed                                      { return s.feeds }
func (s *fakeFeedSource) GetFeed(feedId string) (*persist.DatabaseFeed, error)     { return nil, nil }
func (s *fakeFeedSource) GetPosts(feedId string) ([]persist.FeedPost, error)       { return nil, nil }
func (s *fakeFeedSource) ScheduleFeeds(rl scheduler.RateLimiter, ctx context.Context) error {
	return nil
}

func TestOpmlRenderer_RenderOpml(t *testing.T) {
	t.Run("renders sorted OPML with headers", func(t *testing.T) {
		sources := []common.FeedSource{
			&fakeFeedSource{
				key: "rule34",
				feeds: []common.Feed{
					&fakeFeed{title: "Zeta", text: "Zeta Text", slug: "zeta"},
					&fakeFeed{title: "Alpha", text: "Alpha Text", slug: "alpha"},
				},
			},
			&fakeFeedSource{
				key: "gelbooru",
				feeds: []common.Feed{
					&fakeFeed{title: "Beta", text: "Beta Text", slug: "beta"},
				},
			},
		}

		renderer := NewOpmlRenderer("localhost", 8080, sources)
		req := httptest.NewRequest(http.MethodGet, "/opml", nil)
		rec := httptest.NewRecorder()

		renderer.RenderOpml(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; want %d", rec.Code, http.StatusOK)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/xml; charset=utf-8" {
			t.Errorf("Content-Type = %q; want %q", ct, "application/xml; charset=utf-8")
		}
		if cd := rec.Header().Get("Content-Disposition"); cd != `attachment; filename="kantanfeeds.opml"` {
			t.Errorf("Content-Disposition = %q; want %q", cd, `attachment; filename="kantanfeeds.opml"`)
		}

		var doc OPML
		if err := xml.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
			t.Fatalf("xml.Unmarshal() error: %v", err)
		}
		if doc.Version != "2.0" {
			t.Errorf("Version = %q; want %q", doc.Version, "2.0")
		}
		if doc.Head.Title != "Kantan feeds" {
			t.Errorf("Head.Title = %q; want %q", doc.Head.Title, "Kantan feeds")
		}

		if len(doc.Body.Outlines) != 3 {
			t.Fatalf("len(Outlines) = %d; want 3", len(doc.Body.Outlines))
		}

		// gelbooru comes before rule34; within rule34, Alpha comes before Zeta
		want := []Outline{
			{
				Text:    "Beta Text",
				Title:   "Beta",
				Type:    "atom",
				XMLURL:  "http://localhost:8080/atom/gelbooru/beta",
				HTMLURL: "http://localhost:8080/atom/gelbooru/beta",
			},
			{
				Text:    "Alpha Text",
				Title:   "Alpha",
				Type:    "atom",
				XMLURL:  "http://localhost:8080/atom/rule34/alpha",
				HTMLURL: "http://localhost:8080/atom/rule34/alpha",
			},
			{
				Text:    "Zeta Text",
				Title:   "Zeta",
				Type:    "atom",
				XMLURL:  "http://localhost:8080/atom/rule34/zeta",
				HTMLURL: "http://localhost:8080/atom/rule34/zeta",
			},
		}

		for i, w := range want {
			got := doc.Body.Outlines[i]
			if got != w {
				t.Errorf("Outlines[%d] = %+v; want %+v", i, got, w)
			}
		}
	})

	t.Run("renders empty OPML when no sources", func(t *testing.T) {
		renderer := NewOpmlRenderer("localhost", 8080, nil)
		req := httptest.NewRequest(http.MethodGet, "/opml", nil)
		rec := httptest.NewRecorder()

		renderer.RenderOpml(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; want %d", rec.Code, http.StatusOK)
		}

		var doc OPML
		if err := xml.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
			t.Fatalf("xml.Unmarshal() error: %v", err)
		}
		if len(doc.Body.Outlines) != 0 {
			t.Errorf("len(Outlines) = %d; want 0", len(doc.Body.Outlines))
		}
	})
}
