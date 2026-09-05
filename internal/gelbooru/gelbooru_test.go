package gelbooru

import (
	"errors"
	"testing"
	"time"

	"davidkaj.de/kantan/internal/common"
	"davidkaj.de/kantan/internal/persistence"
	"davidkaj.de/kantan/internal/testutil"
)

func TestSourceKey(t *testing.T) {
	g := &gelbooru{}
	if got := g.SourceKey(); got != "gelbooru" {
		t.Errorf("SourceKey() = %q; want %q", got, "gelbooru")
	}
}

func TestParseGelbooruConfig(t *testing.T) {
	t.Run("valid config data", func(t *testing.T) {
		configData := []byte(`{
			"feeds": [
				{
					"slug": "feed-1",
					"title": "Feed 1",
					"tags": ["tag1", "tag2"],
					"min-score": 10
				},
				{
					"slug": "feed-2",
					"title": "Feed 2"
				}
			]
		}`)

		g := &gelbooru{}
		cfg, err := g.parseGelbooruConfig(configData)
		if err != nil {
			t.Fatalf("parseGelbooruConfig() unexpected error: %v", err)
		}
		if len(cfg.Feeds) != 2 {
			t.Fatalf("len(Feeds) = %d; want 2", len(cfg.Feeds))
		}
		if cfg.Feeds[0].Slug != "feed-1" || cfg.Feeds[0].Title != "Feed 1" || cfg.Feeds[0].MinScore != 10 {
			t.Errorf("Feeds[0] mismatch: got %+v", cfg.Feeds[0])
		}
		if len(cfg.Feeds[0].Tags) != 2 || cfg.Feeds[0].Tags[0] != "tag1" || cfg.Feeds[0].Tags[1] != "tag2" {
			t.Errorf("Feeds[0].Tags mismatch: got %+v", cfg.Feeds[0].Tags)
		}
		if cfg.Feeds[1].Slug != "feed-2" || cfg.Feeds[1].Title != "Feed 2" {
			t.Errorf("Feeds[1] mismatch: got %+v", cfg.Feeds[1])
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		g := &gelbooru{}
		cfg, err := g.parseGelbooruConfig([]byte(`{invalid-json`))
		if err == nil {
			t.Fatal("parseGelbooruConfig() error = nil; want an error")
		}
		if cfg != nil {
			t.Errorf("parseGelbooruConfig() cfg = %#v; want nil", cfg)
		}
	})
}

func TestInitFeeds(t *testing.T) {
	t.Run("successfully inits all valid feeds", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{}
		g := &gelbooru{
			feeds: make(map[string]common.Feed),
		}
		cfg := &gelbooruConfig{
			Feeds: []gelbooruFeed{
				{Slug: "feed-a", Title: "Feed A"},
				{Slug: "feed-b", Title: "Feed B"},
			},
		}

		g.initFeeds(cfg, mockPers)

		if len(g.feeds) != 2 {
			t.Errorf("len(g.feeds) = %d; want 2", len(g.feeds))
		}
		if _, ok := g.feeds["feed-a"]; !ok {
			t.Error("feed-a not found in g.feeds")
		}
		if _, ok := g.feeds["feed-b"]; !ok {
			t.Error("feed-b not found in g.feeds")
		}
		if len(mockPers.CreateCalls) != 2 {
			t.Errorf("mockPers.CreateCalls = %d; want 2", len(mockPers.CreateCalls))
		}
	})

	t.Run("skips feeds that fail to init", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{
			CreateErr: errors.New("database create failure"),
		}
		g := &gelbooru{
			feeds: make(map[string]common.Feed),
		}
		cfg := &gelbooruConfig{
			Feeds: []gelbooruFeed{
				{Slug: "feed-a", Title: "Feed A"},
			},
		}

		g.initFeeds(cfg, mockPers)

		if len(g.feeds) != 0 {
			t.Errorf("len(g.feeds) = %d; want 0", len(g.feeds))
		}
	})
}

func TestDeleteStaleFeeds(t *testing.T) {
	mockPers := &testutil.MockPersistence{}
	g := &gelbooru{
		persistence: mockPers,
	}
	cfg := &gelbooruConfig{
		Feeds: []gelbooruFeed{
			{Slug: "feed-1"},
			{Slug: "feed-2"},
		},
	}

	g.deleteStaleFeeds(cfg, mockPers)

	if len(mockPers.DeleteStaleCalls) != 1 {
		t.Fatalf("DeleteStaleCalls = %d; want 1", len(mockPers.DeleteStaleCalls))
	}
	call := mockPers.DeleteStaleCalls[0]
	if call.SourceKey != "gelbooru" {
		t.Errorf("SourceKey = %q; want %q", call.SourceKey, "gelbooru")
	}
	wantIds := []string{GELBOORU_FEED_TYPE + "feed-1", GELBOORU_FEED_TYPE + "feed-2"}
	if len(call.ActiveFeedIds) != len(wantIds) {
		t.Fatalf("len(ActiveFeedIds) = %d; want %d", len(call.ActiveFeedIds), len(wantIds))
	}
	for i, id := range wantIds {
		if call.ActiveFeedIds[i] != id {
			t.Errorf("ActiveFeedIds[%d] = %q; want %q", i, call.ActiveFeedIds[i], id)
		}
	}
}

func TestParseFeeds(t *testing.T) {
	t.Run("successful parse and initialization", func(t *testing.T) {
		mockReader := &testutil.MockConfigReader{
			Data: []byte(`{
				"feeds": [
					{"slug": "art", "title": "Art Feed"}
				]
			}`),
		}
		mockPers := &testutil.MockPersistence{}
		g := &gelbooru{
			configReader: mockReader,
			feeds:        make(map[string]common.Feed),
			persistence:  mockPers,
		}

		err := g.parseFeeds(mockPers)
		if err != nil {
			t.Fatalf("parseFeeds() unexpected error: %v", err)
		}

		if len(g.feeds) != 1 {
			t.Fatalf("len(g.feeds) = %d; want 1", len(g.feeds))
		}
		if _, ok := g.feeds["art"]; !ok {
			t.Errorf("expected feed 'art' to be present")
		}
		if len(mockPers.DeleteStaleCalls) != 1 {
			t.Errorf("DeleteStaleCalls = %d; want 1", len(mockPers.DeleteStaleCalls))
		}
	})

	t.Run("reader error propagates", func(t *testing.T) {
		mockReader := &testutil.MockConfigReader{
			Err: errors.New("read failed"),
		}
		mockPers := &testutil.MockPersistence{}
		g := &gelbooru{
			configReader: mockReader,
			feeds:        make(map[string]common.Feed),
			persistence:  mockPers,
		}

		err := g.parseFeeds(mockPers)
		if err == nil {
			t.Fatal("parseFeeds() error = nil; want an error")
		}
	})

	t.Run("invalid json returns error", func(t *testing.T) {
		mockReader := &testutil.MockConfigReader{
			Data: []byte(`{invalid`),
		}
		mockPers := &testutil.MockPersistence{}
		g := &gelbooru{
			configReader: mockReader,
			feeds:        make(map[string]common.Feed),
			persistence:  mockPers,
		}

		err := g.parseFeeds(mockPers)
		if err == nil {
			t.Fatal("parseFeeds() error = nil; want an error")
		}
	})
}

func TestNewGelbooruWithConfigReader(t *testing.T) {
	mockPers := &testutil.MockPersistence{}
	mockReader := &testutil.MockConfigReader{
		Data: []byte(`{
			"feeds": [
				{"slug": "custom-feed", "title": "Custom Title"}
			]
		}`),
	}

	source := NewGelbooruWithConfigReader(
		"custom-key",
		"custom-user",
		15,
		5*time.Minute,
		mockPers,
		mockReader,
	)
	if source == nil {
		t.Fatal("NewGelbooruWithConfigReader returned nil")
	}

	g, ok := source.(*gelbooru)
	if !ok {
		t.Fatalf("source is not *gelbooru: %T", source)
	}

	if g.apiKey != "custom-key" {
		t.Errorf("apiKey = %q; want 'custom-key'", g.apiKey)
	}
	if g.userId != "custom-user" {
		t.Errorf("userId = %q; want 'custom-user'", g.userId)
	}
	if g.fetchLimit != 15 {
		t.Errorf("fetchLimit = %d; want 15", g.fetchLimit)
	}
	if g.updateInterval != 5*time.Minute {
		t.Errorf("updateInterval = %v; want 5m", g.updateInterval)
	}
	if len(g.feeds) != 1 {
		t.Errorf("len(feeds) = %d; want 1", len(g.feeds))
	}
	if _, ok := g.feeds["custom-feed"]; !ok {
		t.Error("expected feed 'custom-feed' to be loaded")
	}
}

func TestGetFeed(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{
			GetFeedResp: &persistence.DatabaseFeed{
				Id:    "gelbooru:art",
				Title: "Art",
			},
		}
		g := &gelbooru{
			persistence: mockPers,
		}

		feed, err := g.GetFeed("gelbooru:art")
		if err != nil {
			t.Fatalf("GetFeed() unexpected error: %v", err)
		}
		if feed == nil {
			t.Fatal("GetFeed() returned nil")
		}
		if feed.Id != "gelbooru:art" {
			t.Errorf("feed.Id = %q; want %q", feed.Id, "gelbooru:art")
		}
		if feed.ImageUrl != "https://gelbooru.com/favicon.png" {
			t.Errorf("feed.ImageUrl = %q; want %q", feed.ImageUrl, "https://gelbooru.com/favicon.png")
		}
		if len(mockPers.GetFeedCalls) != 1 || mockPers.GetFeedCalls[0] != "gelbooru:art" {
			t.Errorf("mockPers.GetFeedCalls = %v; want ['gelbooru:art']", mockPers.GetFeedCalls)
		}
	})

	t.Run("error", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{
			GetFeedErr: errors.New("feed not found"),
		}
		g := &gelbooru{
			persistence: mockPers,
		}

		feed, err := g.GetFeed("nonexistent")
		if err == nil {
			t.Fatal("GetFeed() error = nil; want an error")
		}
		if feed != nil {
			t.Errorf("GetFeed() feed = %#v; want nil", feed)
		}
	})
}

func TestGetPosts(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		sampleTime := time.Date(2026, 10, 29, 9, 0, 0, 0, time.UTC)
		mockPers := &testutil.MockPersistence{
			GetPostsResp: []persistence.DatabasePost{
				{
					Id:        "12345",
					FeedId:    "gelbooru:test",
					CreatedAt: sampleTime,
					Data: map[string]string{
						TITLE:        "Sample Title",
						SAMPLE_URL:   "https://example.com/sample.jpg",
						TAGS:         "tag1 tag2",
						CREATOR_NAME: "artist",
						CREATOR_ID:   "99",
					},
				},
				{
					Id:        "67890",
					FeedId:    "gelbooru:test",
					CreatedAt: sampleTime,
					Data:      map[string]string{},
				},
			},
		}
		g := &gelbooru{
			persistence: mockPers,
		}

		posts, err := g.GetPosts("gelbooru:test")
		if err != nil {
			t.Fatalf("GetPosts() unexpected error: %v", err)
		}
		if len(posts) != 2 {
			t.Fatalf("len(posts) = %d; want 2", len(posts))
		}

		// First post checks
		p1 := posts[0]
		if p1.Id() != GELBOORU_FEED_TYPE+"12345" {
			t.Errorf("p1.Id() = %q; want %q", p1.Id(), GELBOORU_FEED_TYPE+"12345")
		}
		if p1.Title() != "Sample Title" {
			t.Errorf("p1.Title() = %q; want 'Sample Title'", p1.Title())
		}
		if p1.Link() != "https://gelbooru.com/index.php?page=post&s=view&id=12345" {
			t.Errorf("p1.Link() = %q", p1.Link())
		}
		if p1.Description() != "tag1 tag2" {
			t.Errorf("p1.Description() = %q; want 'tag1 tag2'", p1.Description())
		}
		expectedContent := "<h3>Sample Title</h3><br><img src=\"https://example.com/sample.jpg\" alt=\"post.Id\"><p>tag1 tag2</p>"
		if p1.Content() != expectedContent {
			t.Errorf("p1.Content() = %q; want %q", p1.Content(), expectedContent)
		}
		if p1.AuthorName() != "artist (99)" {
			t.Errorf("p1.AuthorName() = %q; want 'artist (99)'", p1.AuthorName())
		}
		if !p1.Created().Equal(sampleTime) {
			t.Errorf("p1.Created() = %v; want %v", p1.Created(), sampleTime)
		}

		// Second post checks (fallback title when TITLE data is empty)
		p2 := posts[1]
		if p2.Id() != GELBOORU_FEED_TYPE+"67890" {
			t.Errorf("p2.Id() = %q; want %q", p2.Id(), GELBOORU_FEED_TYPE+"67890")
		}
		if p2.Title() != "67890" {
			t.Errorf("p2.Title() = %q; want fallback '67890'", p2.Title())
		}
		if p2.Content() != "" {
			t.Errorf("p2.Content() = %q; want empty string", p2.Content())
		}
	})

	t.Run("error", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{
			GetPostsErr: errors.New("db error"),
		}
		g := &gelbooru{
			persistence: mockPers,
		}

		posts, err := g.GetPosts("gelbooru:test")
		if err == nil {
			t.Fatal("GetPosts() error = nil; want an error")
		}
		if posts != nil {
			t.Errorf("GetPosts() posts = %#v; want nil", posts)
		}
	})
}

func TestScheduleFeedsRateLimitError(t *testing.T) {
	fakeLimiter := &testutil.FakeRateLimiter{
		Err: errors.New("rate limit config error"),
	}
	g := &gelbooru{
		feeds: map[string]common.Feed{
			"feed-1": &gelbooruFeed{},
		},
	}

	err := g.ScheduleFeeds(fakeLimiter, nil)
	if err == nil {
		t.Fatal("ScheduleFeeds() expected rate limiter error, got nil")
	}
	if err.Error() != "rate limit config error" {
		t.Errorf("error = %q; want 'rate limit config error'", err.Error())
	}
}
