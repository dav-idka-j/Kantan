package common

import (
	"nihas101.de/kantan/internal/scheduler"
)

type FeedFetcherFactory func(
	feed GeneralFeed,
	apiKey string,
	userID string,
	fetchLimit int,
	rateLimitKey string,
) scheduler.Job
