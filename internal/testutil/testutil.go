package testutil

import (
	"context"

	"davidkaj.de/kantan/internal/persistence"
	"davidkaj.de/kantan/internal/scheduler"
)

// Test double for persistence.Persistence.
type MockPersistence struct {
	CreateCalls      []persistence.DatabaseFeed
	CreateErr        error
	DeleteStaleCalls []DeleteStaleCall
	DeleteStaleErr   error
	GetFeedCalls     []string
	GetFeedResp      *persistence.DatabaseFeed
	GetFeedErr       error
	GetPostsCalls    []string
	GetPostsResp     []persistence.DatabasePost
	GetPostsErr      error
	DeleteCalls      []persistence.DatabaseFeed
	DeleteErr        error
	PersistCalls     []persistence.DatabasePost
	PersistErr       error
	CloseCalls       int
}

// Records arguments passed to DeleteStaleFeeds.
type DeleteStaleCall struct {
	SourceKey     string
	ActiveFeedIds []string
}

func (m *MockPersistence) Create(feed persistence.DatabaseFeed) error {
	m.CreateCalls = append(m.CreateCalls, feed)
	return m.CreateErr
}

func (m *MockPersistence) Delete(feed persistence.DatabaseFeed) error {
	m.DeleteCalls = append(m.DeleteCalls, feed)
	return m.DeleteErr
}

func (m *MockPersistence) DeleteStaleFeeds(sourceKey string, activeFeedIds []string) error {
	m.DeleteStaleCalls = append(m.DeleteStaleCalls, DeleteStaleCall{
		SourceKey:     sourceKey,
		ActiveFeedIds: activeFeedIds,
	})
	return m.DeleteStaleErr
}

func (m *MockPersistence) Persist(post persistence.DatabasePost) error {
	m.PersistCalls = append(m.PersistCalls, post)
	return m.PersistErr
}

func (m *MockPersistence) GetFeed(feedId string) (*persistence.DatabaseFeed, error) {
	m.GetFeedCalls = append(m.GetFeedCalls, feedId)
	if m.GetFeedErr != nil {
		return nil, m.GetFeedErr
	}
	return m.GetFeedResp, nil
}

func (m *MockPersistence) GetPosts(feedId string) ([]persistence.DatabasePost, error) {
	m.GetPostsCalls = append(m.GetPostsCalls, feedId)
	if m.GetPostsErr != nil {
		return nil, m.GetPostsErr
	}
	return m.GetPostsResp, nil
}

func (m *MockPersistence) Close() {
	m.CloseCalls++
}

// Test double for scheduler.Job.
type FakeJob struct {
	RateLimitKeyValue string
	RunCalls          int
}

func (j *FakeJob) Run(ctx context.Context) {
	j.RunCalls++
}

func (j *FakeJob) RateLimitKey() string {
	return j.RateLimitKeyValue
}

// Test double for scheduler.Scheduler.
type FakeScheduler struct {
	Started bool
	Ctx     context.Context
}

func (s *FakeScheduler) Start(ctx context.Context) {
	s.Started = true
	s.Ctx = ctx
}

// Records arguments passed to SetLimit.
type SetLimitCall struct {
	Key   string
	Limit int
}

// Test double for scheduler.RateLimiter.
type FakeRateLimiter struct {
	SetLimitCalls []SetLimitCall
	Err           error
}

func (r *FakeRateLimiter) SetLimit(key string, limit int) error {
	r.SetLimitCalls = append(r.SetLimitCalls, SetLimitCall{Key: key, Limit: limit})
	return r.Err
}

func (r *FakeRateLimiter) Do(ctx context.Context, job scheduler.Job) error {
	return nil
}

func (r *FakeRateLimiter) Close() {
	return
}

// Test double for common.ConfigReader.
type MockConfigReader struct {
	Data []byte
	Err  error
}

func (m *MockConfigReader) ReadConfig() ([]byte, error) {
	return m.Data, m.Err
}
