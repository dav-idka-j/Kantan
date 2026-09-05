package common

import (
	"davidkaj.de/kantan/internal/scheduler"
)

type FeedFetcherFactory func(
	feed Feed,
	apiKey string,
	userID string,
	fetchLimit int,
	rateLimitKey string,
) scheduler.Job
