package common

import (
	"context"

	"nihas101.de/kantan/internal/persistence"
	"nihas101.de/kantan/internal/scheduler"
)

type FeedSource interface {
	SourceKey() string
	GetFeeds() []Feed
	GetFeed(feedId string) (*persistence.DatabaseFeed, error)
	GetPosts(feedId string) ([]persistence.FeedPost, error)
	ScheduleFeeds(rateLimiter scheduler.RateLimiter, ctx context.Context) error
}

type Registry struct {
	sources map[string]FeedSource
}

func NewRegistry() *Registry {
	sources := make(map[string]FeedSource)

	return &Registry{
		sources: sources,
	}
}

func (r *Registry) AddSource(feedSource FeedSource) {
	r.sources[feedSource.SourceKey()] = feedSource
}

func (r *Registry) GetSource(sourceKey string) FeedSource {
	return r.sources[sourceKey]
}

func (r *Registry) GetSources() []FeedSource {
	var feedSources []FeedSource
	for _, source := range r.sources {
		feedSources = append(feedSources, source)
	}
	return feedSources
}
