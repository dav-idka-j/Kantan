package rule34

import (
	"context"
	"errors"
	"testing"
	"time"

	"davidkaj.de/kantan/internal/common"
	"davidkaj.de/kantan/internal/persistence"
	"davidkaj.de/kantan/internal/scheduler"
	"davidkaj.de/kantan/internal/testutil"
)

func TestSourceKey(t *testing.T) {
	r := &rule34{}
	if got := r.SourceKey(); got != "rule34" {
		t.Errorf("SourceKey() = %q; want 'rule34'", got)
	}
}

func TestParseRule34Config(t *testing.T) {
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

		r := &rule34{}
		cfg, err := r.parseRule34Config(configData)
		if err != nil {
			t.Fatalf("parseRule34Config() unexpected error: %v", err)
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
		r := &rule34{}
		cfg, err := r.parseRule34Config([]byte(`{invalid-json`))
		if err == nil {
			t.Fatal("parseRule34Config() error = nil; want an error")
		}
		if cfg != nil {
			t.Errorf("parseRule34Config() cfg = %#v; want nil", cfg)
		}
	})
}

func TestInitFeeds(t *testing.T) {
	t.Run("successfully inits all valid feeds", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{}
		r := &rule34{
			feeds: make(map[string]common.Feed),
		}
		cfg := &rule34Config{
			Feeds: []rule34Feed{
				{Slug: "feed-a", Title: "Feed A"},
				{Slug: "feed-b", Title: "Feed B"},
			},
		}

		r.initFeeds(cfg, mockPers)

		if len(r.feeds) != 2 {
			t.Errorf("len(r.feeds) = %d; want 2", len(r.feeds))
		}
		if _, ok := r.feeds["feed-a"]; !ok {
			t.Error("feed-a not found in r.feeds")
		}
		if _, ok := r.feeds["feed-b"]; !ok {
			t.Error("feed-b not found in r.feeds")
		}
		if len(mockPers.CreateCalls) != 2 {
			t.Errorf("mockPers.CreateCalls = %d; want 2", len(mockPers.CreateCalls))
		}
	})

	t.Run("skips feeds that fail to init", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{
			CreateErr: errors.New("database create failure"),
		}
		r := &rule34{
			feeds: make(map[string]common.Feed),
		}
		cfg := &rule34Config{
			Feeds: []rule34Feed{
				{Slug: "feed-a", Title: "Feed A"},
			},
		}

		r.initFeeds(cfg, mockPers)

		if len(r.feeds) != 0 {
			t.Errorf("len(r.feeds) = %d; want 0", len(r.feeds))
		}
	})
}

func TestDeleteStaleFeeds(t *testing.T) {
	mockPers := &testutil.MockPersistence{}
	r := &rule34{
		persistence: mockPers,
	}
	cfg := &rule34Config{
		Feeds: []rule34Feed{
			{Slug: "feed-1"},
			{Slug: "feed-2"},
		},
	}

	r.deleteStaleFeeds(cfg, mockPers)

	if len(mockPers.DeleteStaleCalls) != 1 {
		t.Fatalf("DeleteStaleCalls = %d; want 1", len(mockPers.DeleteStaleCalls))
	}
	call := mockPers.DeleteStaleCalls[0]
	if call.SourceKey != "rule34" {
		t.Errorf("SourceKey = %q; want 'rule34'", call.SourceKey)
	}
	wantIds := []string{RULE34_FEED_TYPE + "feed-1", RULE34_FEED_TYPE + "feed-2"}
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
		r := &rule34{
			configReader: mockReader,
			feeds:        make(map[string]common.Feed),
			persistence:  mockPers,
		}

		err := r.parseFeeds(mockPers)
		if err != nil {
			t.Fatalf("parseFeeds() unexpected error: %v", err)
		}

		if len(r.feeds) != 1 {
			t.Fatalf("len(r.feeds) = %d; want 1", len(r.feeds))
		}
		if _, ok := r.feeds["art"]; !ok {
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
		r := &rule34{
			configReader: mockReader,
			feeds:        make(map[string]common.Feed),
			persistence:  mockPers,
		}

		err := r.parseFeeds(mockPers)
		if err == nil {
			t.Fatal("parseFeeds() error = nil; want an error")
		}
	})

	t.Run("invalid json returns error", func(t *testing.T) {
		mockReader := &testutil.MockConfigReader{
			Data: []byte(`{invalid`),
		}
		mockPers := &testutil.MockPersistence{}
		r := &rule34{
			configReader: mockReader,
			feeds:        make(map[string]common.Feed),
			persistence:  mockPers,
		}

		err := r.parseFeeds(mockPers)
		if err == nil {
			t.Fatal("parseFeeds() error = nil; want an error")
		}
	})
}

func TestNewRule34WithConfigReader(t *testing.T) {
	mockPers := &testutil.MockPersistence{}
	mockReader := &testutil.MockConfigReader{
		Data: []byte(`{
			"feeds": [
				{"slug": "custom-feed", "title": "Custom Title"}
			]
		}`),
	}

	source := NewRule34WithConfigReader(
		"custom-key",
		"custom-user",
		15,
		5*time.Minute,
		mockPers,
		mockReader,
	)
	if source == nil {
		t.Fatal("NewRule34WithConfigReader returned nil")
	}

	r, ok := source.(*rule34)
	if !ok {
		t.Fatalf("source is not *rule34: %T", source)
	}

	if r.apiKey != "custom-key" {
		t.Errorf("apiKey = %q; want 'custom-key'", r.apiKey)
	}
	if r.userId != "custom-user" {
		t.Errorf("userId = %q; want 'custom-user'", r.userId)
	}
	if r.fetchLimit != 15 {
		t.Errorf("fetchLimit = %d; want 15", r.fetchLimit)
	}
	if r.updateInterval != 5*time.Minute {
		t.Errorf("updateInterval = %v; want 5m", r.updateInterval)
	}
	if len(r.feeds) != 1 {
		t.Errorf("len(feeds) = %d; want 1", len(r.feeds))
	}
	if _, ok := r.feeds["custom-feed"]; !ok {
		t.Error("expected feed 'custom-feed' to be loaded")
	}
}

func TestScheduleFeeds(t *testing.T) {
	t.Run("successfully schedules feeds", func(t *testing.T) {
		ctx := context.Background()
		rateLimiter := &testutil.FakeRateLimiter{}
		var fetcherCalls int
		var receivedJobs []scheduler.Job
		var fakeSched testutil.FakeScheduler

		r := &rule34{
			apiKey:     "test-key",
			userId:     "user-123",
			fetchLimit: 10,
			feeds: map[string]common.Feed{
				"1": &rule34Feed{},
				"2": &rule34Feed{},
			},
			newFeedFetcher: func(
				feed common.Feed,
				apiKey string,
				userID string,
				fetchLimit int,
				rateLimitKey string,
			) scheduler.Job {
				fetcherCalls++
				return &testutil.FakeJob{RateLimitKeyValue: rateLimitKey}
			},
			newScheduler: func(
				updateInterval time.Duration,
				jobs []scheduler.Job,
				limiter scheduler.RateLimiter,
			) scheduler.Scheduler {
				receivedJobs = jobs
				return &fakeSched
			},
		}

		err := r.ScheduleFeeds(rateLimiter, ctx)
		if err != nil {
			t.Fatalf("ScheduleFeeds() error: %v", err)
		}
		if fetcherCalls != 2 {
			t.Errorf("fetcherCalls = %d; want 2", fetcherCalls)
		}
		if len(receivedJobs) != 2 {
			t.Errorf("len(receivedJobs) = %d; want 2", len(receivedJobs))
		}
		if !fakeSched.Started {
			t.Error("scheduler was not started")
		}
		if len(rateLimiter.SetLimitCalls) != 1 {
			t.Fatalf("SetLimitCalls = %d; want 1", len(rateLimiter.SetLimitCalls))
		}
		if rateLimiter.SetLimitCalls[0].Key != RULE34_FEED_TYPE {
			t.Errorf("SetLimitCalls[0].Key = %q; want %q", rateLimiter.SetLimitCalls[0].Key, RULE34_FEED_TYPE)
		}
	})

	t.Run("does not start scheduler when no feeds", func(t *testing.T) {
		ctx := context.Background()
		rateLimiter := &testutil.FakeRateLimiter{}
		var fakeSched testutil.FakeScheduler

		r := &rule34{
			apiKey:     "test-key",
			userId:     "user-123",
			fetchLimit: 10,
			feeds:      map[string]common.Feed{},
			newScheduler: func(
				updateInterval time.Duration,
				jobs []scheduler.Job,
				limiter scheduler.RateLimiter,
			) scheduler.Scheduler {
				return &fakeSched
			},
		}

		err := r.ScheduleFeeds(rateLimiter, ctx)
		if err != nil {
			t.Fatalf("ScheduleFeeds() unexpected error: %v", err)
		}
		if fakeSched.Started {
			t.Error("scheduler started without feeds")
		}
	})

	t.Run("rate limit error propagates", func(t *testing.T) {
		fakeLimiter := &testutil.FakeRateLimiter{
			Err: errors.New("rate limit failure"),
		}
		r := &rule34{
			feeds: map[string]common.Feed{
				"1": &rule34Feed{},
			},
		}

		err := r.ScheduleFeeds(fakeLimiter, context.Background())
		if err == nil {
			t.Fatal("ScheduleFeeds() error = nil; want error")
		}
	})
}

func TestGetFeed(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{
			GetFeedResp: &persistence.DatabaseFeed{
				Id:    "rule34:art",
				Title: "Art",
			},
		}
		r := &rule34{
			persistence: mockPers,
		}

		feed, err := r.GetFeed("rule34:art")
		if err != nil {
			t.Fatalf("GetFeed() unexpected error: %v", err)
		}
		if feed == nil {
			t.Fatal("GetFeed() returned nil")
		}
		if feed.Id != "rule34:art" {
			t.Errorf("feed.Id = %q; want 'rule34:art'", feed.Id)
		}
		if feed.ImageUrl != "https://rule34.xxx/favicon.png" {
			t.Errorf("feed.ImageUrl = %q; want 'https://rule34.xxx/favicon.png'", feed.ImageUrl)
		}
		if len(mockPers.GetFeedCalls) != 1 || mockPers.GetFeedCalls[0] != "rule34:art" {
			t.Errorf("mockPers.GetFeedCalls = %v; want ['rule34:art']", mockPers.GetFeedCalls)
		}
	})

	t.Run("error", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{
			GetFeedErr: errors.New("feed not found"),
		}
		r := &rule34{
			persistence: mockPers,
		}

		feed, err := r.GetFeed("nonexistent")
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
					FeedId:    "rule34:test",
					CreatedAt: sampleTime,
					Data: map[string]string{
						TITLE:        "Sample Title",
						SAMPLE_URL:   "https://example.com/sample.jpg",
						TAGS:         "tag1 tag2",
						CREATOR_NAME: "artist",
						CREATOR_ID:   "user42",
					},
				},
				{
					Id:        "67890",
					FeedId:    "rule34:test",
					CreatedAt: sampleTime,
					Data:      map[string]string{},
				},
			},
		}
		r := &rule34{
			persistence: mockPers,
		}

		posts, err := r.GetPosts("rule34:test")
		if err != nil {
			t.Fatalf("GetPosts() unexpected error: %v", err)
		}
		if len(posts) != 2 {
			t.Fatalf("len(posts) = %d; want 2", len(posts))
		}

		p1 := posts[0]
		if p1.Id() != RULE34_FEED_TYPE+"12345" {
			t.Errorf("p1.Id() = %q; want %q", p1.Id(), RULE34_FEED_TYPE+"12345")
		}
		if p1.Title() != "Sample Title" {
			t.Errorf("p1.Title() = %q; want 'Sample Title'", p1.Title())
		}
		if p1.Link() != "https://rule34.xxx/index.php?page=post&s=view&id=12345" {
			t.Errorf("p1.Link() = %q", p1.Link())
		}
		if p1.Description() != "tag1 tag2" {
			t.Errorf("p1.Description() = %q; want 'tag1 tag2'", p1.Description())
		}
		expectedContent := "<h3>Sample Title</h3><br><img src=\"https://example.com/sample.jpg\" alt=\"post.Id\"><p>tag1 tag2</p>"
		if p1.Content() != expectedContent {
			t.Errorf("p1.Content() = %q; want %q", p1.Content(), expectedContent)
		}
		if p1.AuthorName() != "artist (user42)" {
			t.Errorf("p1.AuthorName() = %q; want 'artist (user42)'", p1.AuthorName())
		}

		p2 := posts[1]
		if p2.Id() != RULE34_FEED_TYPE+"67890" {
			t.Errorf("p2.Id() = %q; want %q", p2.Id(), RULE34_FEED_TYPE+"67890")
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
		r := &rule34{
			persistence: mockPers,
		}

		posts, err := r.GetPosts("rule34:test")
		if err == nil {
			t.Fatal("GetPosts() error = nil; want an error")
		}
		if posts != nil {
			t.Errorf("GetPosts() posts = %#v; want nil", posts)
		}
	})
}
