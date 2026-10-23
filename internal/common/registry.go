package common

import (
	"context"

	"nihas101.de/kantan/internal/persistence"
	"nihas101.de/kantan/internal/scheduler"
)

type FeedSource interface {
	SourceKey() string
	// TODO: Should InternalFeed become DBFeed and should we define a separete feed here? e.g. we don't need the image in the internal feed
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

func (r *Registry) Sources() map[string]FeedSource {
	return r.sources
}
