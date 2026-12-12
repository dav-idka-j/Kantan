package gelbooru

import (
	"errors"
	"testing"
	"time"

	"davidkaj.de/kantan/internal/common"
	"davidkaj.de/kantan/internal/testutil"
)

type fakeGelbooruRequest struct {
	resp *GelbooruResponse
	err  error
}

func (f *fakeGelbooruRequest) execute() (*GelbooruResponse, error) {
	return f.resp, f.err
}

type fakeGelbooruRequestFactory struct {
	req       GelbooruRequest
	err       error
	gotAPIKey string
	gotUserID string
	gotLimit  int
	gotTags   []string
}

func (f *fakeGelbooruRequestFactory) NewRequest(apiKey string, userId string, limit int, tags []string) (GelbooruRequest, error) {
	f.gotAPIKey = apiKey
	f.gotUserID = userId
	f.gotLimit = limit
	f.gotTags = tags
	if f.err != nil {
		return nil, f.err
	}
	return f.req, nil
}

func TestGelbooruFeedAccessors(t *testing.T) {
	feed := gelbooruFeed{
		Slug:  "my-slug",
		Title: "My Title",
	}

	if got := feed.feedId(); got != GELBOORU_FEED_TYPE+"my-slug" {
		t.Errorf("feedId() = %q; want %q", got, GELBOORU_FEED_TYPE+"my-slug")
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

func TestGelbooruFeedInitFeed(t *testing.T) {
	t.Run("successfully initializes feed and creates in persistence", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{}
		cb := common.NewCB[*GelbooruResponse]("test-cb")
		factory := &fakeGelbooruRequestFactory{}
		feed := &gelbooruFeed{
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
		if created.Id != GELBOORU_FEED_TYPE+"test-slug" {
			t.Errorf("created.Id = %q; want %q", created.Id, GELBOORU_FEED_TYPE+"test-slug")
		}
		if created.Title != "Test Title" {
			t.Errorf("created.Title = %q; want %q", created.Title, "Test Title")
		}
	})

	t.Run("returns error when persistence Create fails", func(t *testing.T) {
		wantErr := errors.New("create failed")
		mockPers := &testutil.MockPersistence{CreateErr: wantErr}
		cb := common.NewCB[*GelbooruResponse]("test-cb")
		factory := &fakeGelbooruRequestFactory{}
		feed := &gelbooruFeed{
			Slug:  "test-slug",
			Title: "Test Title",
		}

		err := feed.InitFeed(mockPers, cb, factory)
		if !errors.Is(err, wantErr) {
			t.Errorf("InitFeed() error = %v; want %v", err, wantErr)
		}
	})
}

func TestGelbooruFeedFetchPosts(t *testing.T) {
	t.Run("fetches and persists posts with min score tag", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{}
		cb := common.NewCB[*GelbooruResponse]("test-fetch-ok")

		createdAt := "Mon Jan 02 15:04:05 -0700 2006"
		wantTime, _ := time.Parse(time.RubyDate, createdAt)

		factory := &fakeGelbooruRequestFactory{
			req: &fakeGelbooruRequest{
				resp: &GelbooruResponse{
					Post: []Post{
						{
							Id:        12345,
							Title:     "Post Title",
							SampleUrl: "https://example.com/sample.jpg",
							Tags:      "tag1 tag2",
							CreatorId: 99,
							CreatedAt: createdAt,
						},
					},
				},
			},
		}

		feed := gelbooruFeed{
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
		if post.FeedId != GELBOORU_FEED_TYPE+"art-feed" {
			t.Errorf("post.FeedId = %q; want %q", post.FeedId, GELBOORU_FEED_TYPE+"art-feed")
		}
		if !post.CreatedAt.Equal(wantTime) {
			t.Errorf("post.CreatedAt = %v; want %v", post.CreatedAt, wantTime)
		}
		if post.Data[TITLE] != "Post Title" ||
			post.Data[SAMPLE_URL] != "https://example.com/sample.jpg" ||
			post.Data[TAGS] != "tag1 tag2" ||
			post.Data[CREATOR_NAME] != "art-feed" ||
			post.Data[CREATOR_ID] != "99" {
			t.Errorf("post.Data = %+v; mismatch", post.Data)
		}
	})

	t.Run("does not append score tag when MinScore is 0", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{}
		cb := common.NewCB[*GelbooruResponse]("test-fetch-no-score")
		factory := &fakeGelbooruRequestFactory{
			req: &fakeGelbooruRequest{resp: &GelbooruResponse{}},
		}

		feed := gelbooruFeed{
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
		cb := common.NewCB[*GelbooruResponse]("test-fetch-build-err")
		factory := &fakeGelbooruRequestFactory{
			err: errors.New("build error"),
		}

		feed := gelbooruFeed{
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
		cb := common.NewCB[*GelbooruResponse]("test-fetch-exec-err")
		factory := &fakeGelbooruRequestFactory{
			req: &fakeGelbooruRequest{err: errors.New("http error")},
		}

		feed := gelbooruFeed{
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

	t.Run("continues persisting remaining posts on parse or persist error", func(t *testing.T) {
		mockPers := &testutil.MockPersistence{
			PersistErr: errors.New("db error"),
		}
		cb := common.NewCB[*GelbooruResponse]("test-fetch-persist-err")
		factory := &fakeGelbooruRequestFactory{
			req: &fakeGelbooruRequest{
				resp: &GelbooruResponse{
					Post: []Post{
						{Id: 1, CreatedAt: "invalid-date"},
						{Id: 2, CreatedAt: "Mon Jan 02 15:04:05 -0700 2006"},
					},
				},
			},
		}

		feed := gelbooruFeed{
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
