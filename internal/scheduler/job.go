package scheduler

type Job interface {
	Run()
	RateLimitKey() string
}
