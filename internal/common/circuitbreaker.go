package common

import (
	"time"

	"github.com/sony/gobreaker/v2"
)

type Circuitbreaker[T any] struct {
	cb *gobreaker.CircuitBreaker[T]
}

func NewCB[T any](name string) *Circuitbreaker[T] {
	cbSettings := gobreaker.Settings{
		Name:        name,
		MaxRequests: 1,               // probes allowed while half-open
		Interval:    2 * time.Minute, // reset closed-state counts
		Timeout:     2 * time.Minute, // open state before a probe is allowed
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= 3
		},
	}
	return &Circuitbreaker[T]{
		cb: gobreaker.NewCircuitBreaker[T](cbSettings),
	}
}

func (cb *Circuitbreaker[T]) Execute(fn func() (T, error)) (T, error) {
	return cb.cb.Execute(fn)
}
