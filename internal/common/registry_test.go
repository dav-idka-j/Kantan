package common

import (
	"context"
	"testing"

	"davidkaj.de/kantan/internal/persistence"
	"davidkaj.de/kantan/internal/scheduler"
)

type fakeFeedSource struct {
	key string
}

func (f *fakeFeedSource) SourceKey() string { return f.key }
func (f *fakeFeedSource) GetFeeds() []Feed  { return nil }
func (f *fakeFeedSource) GetFeed(feedId string) (*persistence.DatabaseFeed, error) {
	return nil, nil
}
func (f *fakeFeedSource) GetPosts(feedId string) ([]persistence.FeedPost, error) {
	return nil, nil
}
func (f *fakeFeedSource) ScheduleFeeds(rateLimiter scheduler.RateLimiter, ctx context.Context) error {
	return nil
}

func TestRegistry(t *testing.T) {
	t.Run("empty registry", func(t *testing.T) {
		r := NewRegistry()

		if got := r.GetSource("missing"); got != nil {
			t.Errorf("GetSource(\"missing\") = %v; want nil", got)
		}
		if got := r.GetSources(); len(got) != 0 {
			t.Errorf("len(GetSources()) = %d; want 0", len(got))
		}
	})

	t.Run("add and get sources", func(t *testing.T) {
		r := NewRegistry()
		s1 := &fakeFeedSource{key: "gelbooru"}
		s2 := &fakeFeedSource{key: "rule34"}

		r.AddSource(s1)
		r.AddSource(s2)

		if got := r.GetSource("gelbooru"); got != s1 {
			t.Errorf("GetSource(\"gelbooru\") = %v; want %v", got, s1)
		}
		if got := r.GetSource("rule34"); got != s2 {
			t.Errorf("GetSource(\"rule34\") = %v; want %v", got, s2)
		}

		sources := r.GetSources()
		if len(sources) != 2 {
			t.Fatalf("len(GetSources()) = %d; want 2", len(sources))
		}
	})

	t.Run("overwrites source with same key", func(t *testing.T) {
		r := NewRegistry()
		s1 := &fakeFeedSource{key: "gelbooru"}
		s2 := &fakeFeedSource{key: "gelbooru"}

		r.AddSource(s1)
		r.AddSource(s2)

		if got := r.GetSource("gelbooru"); got != s2 {
			t.Errorf("GetSource(\"gelbooru\") = %v; want %v", got, s2)
		}
		if got := len(r.GetSources()); got != 1 {
			t.Errorf("len(GetSources()) = %d; want 1", got)
		}
	})
}
