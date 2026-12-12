package persistence

import (
	"context"
	"testing"
	"time"
)

func newTestSQLite(t *testing.T, cacheSize int) Persistence {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	p := NewSqlite(":memory:", cacheSize, ctx)
	t.Cleanup(p.Close)
	return p
}

func TestSQLite(t *testing.T) {
	now := time.Date(2026, time.December, 12, 6, 0, 0, 0, time.UTC)

	t.Run("Create and GetFeed", func(t *testing.T) {
		p := newTestSQLite(t, 10)
		feed := *NewDatabaseFeed("gelbooru:art", "Art Feed", now)

		if err := p.Create(feed); err != nil {
			t.Fatalf("Create() unexpected error: %v", err)
		}

		// Creating the same feed again should be a no-op (ON CONFLICT DO NOTHING)
		if err := p.Create(feed); err != nil {
			t.Fatalf("Create() duplicate unexpected error: %v", err)
		}

		got, err := p.GetFeed("gelbooru:art")
		if err != nil {
			t.Fatalf("GetFeed() unexpected error: %v", err)
		}
		if got.Id != "gelbooru:art" || got.Title != "Art Feed" {
			t.Errorf("GetFeed() = %+v; want Id=gelbooru:art, Title=Art Feed", got)
		}
	})

	t.Run("GetFeed returns error when not found", func(t *testing.T) {
		p := newTestSQLite(t, 10)

		got, err := p.GetFeed("nonexistent")
		if err == nil {
			t.Fatalf("GetFeed() error = nil; want error (got %+v)", got)
		}
	})

	t.Run("Persist and GetPosts returns posts in descending order", func(t *testing.T) {
		p := newTestSQLite(t, 2)
		_ = p.Create(*NewDatabaseFeed("gelbooru:art", "Art Feed", now))

		p1 := *NewDatabasePost("100", "gelbooru:art", now.Add(1*time.Minute), map[string]string{"Title": "First"})
		p2 := *NewDatabasePost("200", "gelbooru:art", now.Add(2*time.Minute), map[string]string{"Title": "Second"})
		p3 := *NewDatabasePost("300", "gelbooru:art", now.Add(3*time.Minute), map[string]string{"Title": "Third"})

		for _, post := range []DatabasePost{p1, p2, p3} {
			if err := p.Persist(post); err != nil {
				t.Fatalf("Persist() unexpected error: %v", err)
			}
		}

		posts, err := p.GetPosts("gelbooru:art")
		if err != nil {
			t.Fatalf("GetPosts() unexpected error: %v", err)
		}
		if len(posts) != 3 {
			t.Fatalf("len(GetPosts()) = %d; want 3", len(posts))
		}
		if posts[0].Id != "300" || posts[1].Id != "200" || posts[2].Id != "100" {
			t.Errorf("post order = [%s %s %s]; want [300 200 100]", posts[0].Id, posts[1].Id, posts[2].Id)
		}
		if posts[0].Data["Title"] != "Third" {
			t.Errorf("posts[0].Data[\"Title\"] = %q; want %q", posts[0].Data["Title"], "Third")
		}
	})

	t.Run("Delete removes feed", func(t *testing.T) {
		p := newTestSQLite(t, 10)
		feed := *NewDatabaseFeed("gelbooru:art", "Art Feed", now)
		_ = p.Create(feed)

		if err := p.Delete(feed); err != nil {
			t.Fatalf("Delete() unexpected error: %v", err)
		}

		if _, err := p.GetFeed("gelbooru:art"); err == nil {
			t.Error("GetFeed() after Delete succeeded; want error")
		}
	})

	t.Run("DeleteStaleFeeds removes only stale feeds for sourceKey", func(t *testing.T) {
		p := newTestSQLite(t, 10)
		_ = p.Create(*NewDatabaseFeed("gelbooru:active", "Active", now))
		_ = p.Create(*NewDatabaseFeed("gelbooru:stale", "Stale", now))
		_ = p.Create(*NewDatabaseFeed("rule34:other", "Other", now))

		if err := p.DeleteStaleFeeds("gelbooru", []string{"gelbooru:active"}); err != nil {
			t.Fatalf("DeleteStaleFeeds() unexpected error: %v", err)
		}

		if _, err := p.GetFeed("gelbooru:active"); err != nil {
			t.Errorf("expected gelbooru:active to remain, got err: %v", err)
		}
		if _, err := p.GetFeed("gelbooru:stale"); err == nil {
			t.Error("expected gelbooru:stale to be deleted")
		}
		if _, err := p.GetFeed("rule34:other"); err != nil {
			t.Errorf("expected rule34:other to remain, got err: %v", err)
		}
	})
}
