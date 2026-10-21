package common

import (
	"nihas101.de/kantan/internal/scheduler"
)

type FeedFetcherFactory func(
	feed Feed,
	apiKey string,
	userID string,
	fetchLimit int,
	rateLimitKey string,
) scheduler.Job
