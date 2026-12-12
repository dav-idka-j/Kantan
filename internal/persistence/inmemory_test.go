package persistence

import (
	"testing"
	"time"
)

func TestInMemory(t *testing.T) {
	now := time.Date(2026, time.December, 12, 6, 0, 0, 0, time.UTC)

	t.Run("Create and GetFeed", func(t *testing.T) {
		p := NewInMemory(10)
		feed := *NewDatabaseFeed("feed-1", "Feed One", now)

		if err := p.Create(feed); err != nil {
			t.Fatalf("Create() unexpected error: %v", err)
		}

		got, err := p.GetFeed("feed-1")
		if err != nil {
			t.Fatalf("GetFeed() unexpected error: %v", err)
		}
		if got.Id != "feed-1" || got.Title != "Feed One" {
			t.Errorf("GetFeed() = %+v; want Id=feed-1, Title=Feed One", got)
		}
	})

	t.Run("Persist and GetPosts sorts descending by Id", func(t *testing.T) {
		p := NewInMemory(10)
		p1 := *NewDatabasePost("100", "feed-1", now, map[string]string{"k": "v1"})
		p2 := *NewDatabasePost("300", "feed-1", now, map[string]string{"k": "v2"})
		p3 := *NewDatabasePost("200", "feed-1", now, map[string]string{"k": "v3"})

		for _, post := range []DatabasePost{p1, p2, p3} {
			if err := p.Persist(post); err != nil {
				t.Fatalf("Persist() unexpected error: %v", err)
			}
		}

		posts, err := p.GetPosts("feed-1")
		if err != nil {
			t.Fatalf("GetPosts() unexpected error: %v", err)
		}
		if len(posts) == 0 {
			t.Fatal("GetPosts() returned 0 posts")
		}
		if posts[0].Id != "300" {
			t.Errorf("posts[0].Id = %q; want %q", posts[0].Id, "300")
		}
	})

	t.Run("Delete removes feed and its posts", func(t *testing.T) {
		p := NewInMemory(10)
		feed := *NewDatabaseFeed("feed-1", "Feed One", now)
		_ = p.Create(feed)
		_ = p.Persist(*NewDatabasePost("100", "feed-1", now, nil))

		if err := p.Delete(feed); err != nil {
			t.Fatalf("Delete() unexpected error: %v", err)
		}

		gotFeed, err := p.GetFeed("feed-1")
		if err != nil {
			t.Fatalf("GetFeed() unexpected error: %v", err)
		}
		if gotFeed.Id != "" {
			t.Errorf("GetFeed() after Delete = %+v; want zero-value", gotFeed)
		}

		posts, err := p.GetPosts("feed-1")
		if err != nil {
			t.Fatalf("GetPosts() unexpected error: %v", err)
		}
		if len(posts) != 0 {
			t.Errorf("GetPosts() after Delete = %d; want 0", len(posts))
		}
	})

	t.Run("DeleteStaleFeeds returns nil", func(t *testing.T) {
		p := NewInMemory(10)
		if err := p.DeleteStaleFeeds("gelbooru", []string{"feed-1"}); err != nil {
			t.Errorf("DeleteStaleFeeds() unexpected error: %v", err)
		}
	})

	t.Run("Close clears all feeds and posts", func(t *testing.T) {
		p := NewInMemory(10)
		_ = p.Create(*NewDatabaseFeed("feed-1", "Feed One", now))
		_ = p.Persist(*NewDatabasePost("100", "feed-1", now, nil))

		p.Close()

		gotFeed, _ := p.GetFeed("feed-1")
		if gotFeed.Id != "" {
			t.Errorf("GetFeed() after Close = %+v; want zero-value", gotFeed)
		}
		posts, _ := p.GetPosts("feed-1")
		if len(posts) != 0 {
			t.Errorf("GetPosts() after Close = %d; want 0", len(posts))
		}
	})
}
