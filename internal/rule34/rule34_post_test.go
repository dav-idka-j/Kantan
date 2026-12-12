package rule34

import (
	"testing"
	"time"

	"davidkaj.de/kantan/internal/persistence"
)

func TestNewRule34Post(t *testing.T) {
	createdAt := time.Date(2026, time.December, 12, 6, 0, 0, 0, time.UTC)

	t.Run("with all fields populated", func(t *testing.T) {
		dbPost := persistence.DatabasePost{
			Id:        "12345",
			FeedId:    RULE34_FEED_TYPE + "art-feed",
			CreatedAt: createdAt,
			Data: map[string]string{
				TITLE:        "My Artwork",
				SAMPLE_URL:   "https://example.com/sample.jpg",
				TAGS:         "tag1 tag2",
				CREATOR_NAME: "art-feed",
				CREATOR_ID:   "creator-owner",
			},
		}

		post := NewRule34Post(dbPost)

		if got := post.Id(); got != RULE34_FEED_TYPE+"12345" {
			t.Errorf("Id() = %q; want %q", got, RULE34_FEED_TYPE+"12345")
		}
		if got := post.Title(); got != "My Artwork" {
			t.Errorf("Title() = %q; want %q", got, "My Artwork")
		}
		if got := post.Link(); got != "https://rule34.xxx/index.php?page=post&s=view&id=12345" {
			t.Errorf("Link() = %q; want %q", got, "https://rule34.xxx/index.php?page=post&s=view&id=12345")
		}
		if got := post.Description(); got != "tag1 tag2" {
			t.Errorf("Description() = %q; want %q", got, "tag1 tag2")
		}
		wantContent := `<h3>My Artwork</h3><br><img src="https://example.com/sample.jpg" alt="post.Id"><p>tag1 tag2</p>`
		if got := post.Content(); got != wantContent {
			t.Errorf("Content() = %q; want %q", got, wantContent)
		}
		if got := post.AuthorName(); got != "art-feed (creator-owner)" {
			t.Errorf("AuthorName() = %q; want %q", got, "art-feed (creator-owner)")
		}
		if got := post.AuthorEmail(); got != "" {
			t.Errorf("AuthorEmail() = %q; want %q", got, "")
		}
		if got := post.Created(); !got.Equal(createdAt) {
			t.Errorf("Created() = %v; want %v", got, createdAt)
		}
	})

	t.Run("falls back to post Id when Title is empty", func(t *testing.T) {
		dbPost := persistence.DatabasePost{
			Id:        "67890",
			CreatedAt: createdAt,
			Data: map[string]string{
				SAMPLE_URL: "https://example.com/sample2.jpg",
				TAGS:       "tag3",
			},
		}

		post := NewRule34Post(dbPost)

		if got := post.Title(); got != "67890" {
			t.Errorf("Title() = %q; want %q", got, "67890")
		}
		wantContent := `<h3>67890</h3><br><img src="https://example.com/sample2.jpg" alt="post.Id"><p>tag3</p>`
		if got := post.Content(); got != wantContent {
			t.Errorf("Content() = %q; want %q", got, wantContent)
		}
	})

	t.Run("empty Content when SampleUrl is empty", func(t *testing.T) {
		dbPost := persistence.DatabasePost{
			Id:        "11111",
			CreatedAt: createdAt,
			Data: map[string]string{
				TITLE: "No Image",
				TAGS:  "tag4",
			},
		}

		post := NewRule34Post(dbPost)

		if got := post.Content(); got != "" {
			t.Errorf("Content() = %q; want %q", got, "")
		}
	})
}
