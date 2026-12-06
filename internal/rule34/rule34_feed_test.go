package rule34

import (
	"errors"
	"testing"

	"davidkaj.de/kantan/internal/common"
	"davidkaj.de/kantan/internal/testutil"
)

type fakeRule34Request struct {
	resp *Rule34Response
	err  error
}

func (f *fakeRule34Request) execute() (*Rule34Response, error) {
	return f.resp, f.err
}

type fakeRule34RequestFactory struct {
	req       Rule34Request
	err       error
	gotAPIKey string
	gotUserID string
	gotLimit  int
	gotTags   []string
}

func (f *fakeRule34RequestFactory) NewRequest(apiKey string, userId string, limit int, tags []string) (Rule34Request, error) {
	f.gotAPIKey = apiKey
	f.gotUserID = userId
	f.gotLimit = limit
	f.gotTags = tags
	if f.err != nil {
		return nil, f.err
	}
	return f.req, nil
}

func TestRule34FeedAccessors(t *testing.T) {
	feed := rule34Feed{
		Slug:  "my-slug",
		Title: "My Title",
	}

	if got := feed.feedId(); got != RULE34_FEED_TYPE+"my-slug" {
		t.Errorf("feedId() = %q; want %q", got, RULE34_FEED_TYPE+"my-slug")
	}
	if got := feed.FeedTitle(); got != "My Title" {
		t.Errorf("FeedTitle() = %q; want %q", got, "My Title")
	}
	if got := feed.FeedText(); got != "My Title" {
		t.Errorf("FeedText() = %q; want %q", got, "My Title")
	}
	if got := feed.FeedSlug(); got != "my-slug" {
		t.Errorf("FeedSlug() = %q; want %q", got, "my-slug")
	}
}

func TestRule34FeedInitFeed(t *testing.T) {
	t.Run("successfully initializes feed and creates in persistence", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{}
		cb := common.NewCB[*Rule34Response]("test-cb")
		factory := &fakeRule34RequestFactory{}
		feed := &rule34Feed{
			Slug:  "test-slug",
			Title: "Test Title",
		}

		err := feed.InitFeed(mockPers, cb, factory)
		if err != nil {
			t.Fatalf("InitFeed() unexpected error: %v", err)
		}

		if feed.persistence != mockPers {
			t.Error("feed.persistence was not set")
		}
		if feed.circuitbreaker != cb {
			t.Error("feed.circuitbreaker was not set")
		}
		if feed.requestFactory != factory {
			t.Error("feed.requestFactory was not set")
		}
		if len(mockPers.CreateCalls) != 1 {
			t.Fatalf("CreateCalls = %d; want 1", len(mockPers.CreateCalls))
		}
		created := mockPers.CreateCalls[0]
		if created.Id != RULE34_FEED_TYPE+"test-slug" {
			t.Errorf("created.Id = %q; want %q", created.Id, RULE34_FEED_TYPE+"test-slug")
		}
		if created.Title != "Test Title" {
			t.Errorf("created.Title = %q; want %q", created.Title, "Test Title")
		}
	})

	t.Run("returns error when persistence Create fails", func(t *testing.T) {
		wantErr := errors.New("create failed")
		mockPers := &testutil.MockPersistence{CreateErr: wantErr}
		cb := common.NewCB[*Rule34Response]("test-cb")
		factory := &fakeRule34RequestFactory{}
		feed := &rule34Feed{
			Slug:  "test-slug",
			Title: "Test Title",
		}

		err := feed.InitFeed(mockPers, cb, factory)
		if !errors.Is(err, wantErr) {
			t.Errorf("InitFeed() error = %v; want %v", err, wantErr)
		}
	})
}

func TestRule34FeedFetchPosts(t *testing.T) {
	t.Run("fetches and persists posts with min score tag", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{}
		cb := common.NewCB[*Rule34Response]("test-fetch-ok")

		factory := &fakeRule34RequestFactory{
			req: &fakeRule34Request{
				resp: &Rule34Response{
					Posts: []Post{
						{
							Id:        12345,
							SampleUrl: "https://example.com/sample.jpg",
							Tags:      "tag1 tag2",
							Owner:     "creator-owner",
						},
					},
				},
			},
		}

		feed := rule34Feed{
			Slug:           "art-feed",
			Title:          "Art Feed",
			Tags:           []string{"tag1", "tag2"},
			MinScore:       50,
			persistence:    mockPers,
			circuitbreaker: cb,
			requestFactory: factory,
		}

		feed.FetchPosts("my-api-key", "my-user-id", 25)

		if factory.gotAPIKey != "my-api-key" || factory.gotUserID != "my-user-id" || factory.gotLimit != 25 {
			t.Errorf("request args = (%q, %q, %d); want (%q, %q, %d)", factory.gotAPIKey, factory.gotUserID, factory.gotLimit, "my-api-key", "my-user-id", 25)
		}
		if len(factory.gotTags) != 3 || factory.gotTags[0] != "tag1" || factory.gotTags[1] != "tag2" || factory.gotTags[2] != "score:>50" {
			t.Errorf("gotTags = %v; want [tag1 tag2 score:>50]", factory.gotTags)
		}

		if len(mockPers.PersistCalls) != 1 {
			t.Fatalf("PersistCalls = %d; want 1", len(mockPers.PersistCalls))
		}
		post := mockPers.PersistCalls[0]
		if post.Id != "12345" {
			t.Errorf("post.Id = %q; want %q", post.Id, "12345")
		}
		if post.FeedId != RULE34_FEED_TYPE+"art-feed" {
			t.Errorf("post.FeedId = %q; want %q", post.FeedId, RULE34_FEED_TYPE+"art-feed")
		}
		if post.Data[TITLE] != "12345" ||
			post.Data[SAMPLE_URL] != "https://example.com/sample.jpg" ||
			post.Data[TAGS] != "tag1 tag2" ||
			post.Data[CREATOR_NAME] != "art-feed" ||
			post.Data[CREATOR_ID] != "creator-owner" {
			t.Errorf("post.Data = %+v; mismatch", post.Data)
		}
	})

	t.Run("does not append score tag when MinScore is 0", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{}
		cb := common.NewCB[*Rule34Response]("test-fetch-no-score")
		factory := &fakeRule34RequestFactory{
			req: &fakeRule34Request{resp: &Rule34Response{}},
		}

		feed := rule34Feed{
			Slug:           "art-feed",
			Tags:           []string{"tag1"},
			MinScore:       0,
			persistence:    mockPers,
			circuitbreaker: cb,
			requestFactory: factory,
		}

		feed.FetchPosts("k", "u", 10)

		if len(factory.gotTags) != 1 || factory.gotTags[0] != "tag1" {
			t.Errorf("gotTags = %v; want [tag1]", factory.gotTags)
		}
	})

	t.Run("returns early when building request fails", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{}
		cb := common.NewCB[*Rule34Response]("test-fetch-build-err")
		factory := &fakeRule34RequestFactory{
			err: errors.New("build error"),
		}

		feed := rule34Feed{
			Slug:           "art-feed",
			Title:          "Art Feed",
			persistence:    mockPers,
			circuitbreaker: cb,
			requestFactory: factory,
		}

		feed.FetchPosts("k", "u", 10)

		if len(mockPers.PersistCalls) != 0 {
			t.Errorf("PersistCalls = %d; want 0", len(mockPers.PersistCalls))
		}
	})

	t.Run("returns early when request execution fails", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{}
		cb := common.NewCB[*Rule34Response]("test-fetch-exec-err")
		factory := &fakeRule34RequestFactory{
			req: &fakeRule34Request{err: errors.New("http error")},
		}

		feed := rule34Feed{
			Slug:           "art-feed",
			Title:          "Art Feed",
			persistence:    mockPers,
			circuitbreaker: cb,
			requestFactory: factory,
		}

		feed.FetchPosts("k", "u", 10)

		if len(mockPers.PersistCalls) != 0 {
			t.Errorf("PersistCalls = %d; want 0", len(mockPers.PersistCalls))
		}
	})

	t.Run("continues persisting remaining posts on persist error", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{
			PersistErr: errors.New("db error"),
		}
		cb := common.NewCB[*Rule34Response]("test-fetch-persist-err")
		factory := &fakeRule34RequestFactory{
			req: &fakeRule34Request{
				resp: &Rule34Response{
					Posts: []Post{
						{Id: 1},
						{Id: 2},
					},
				},
			},
		}

		feed := rule34Feed{
			Slug:           "art-feed",
			persistence:    mockPers,
			circuitbreaker: cb,
			requestFactory: factory,
		}

		feed.FetchPosts("k", "u", 10)

		if len(mockPers.PersistCalls) != 2 {
			t.Errorf("PersistCalls = %d; want 2", len(mockPers.PersistCalls))
		}
	})
}
