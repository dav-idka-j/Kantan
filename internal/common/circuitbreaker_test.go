package common

import (
	"errors"
	"testing"

	"github.com/sony/gobreaker/v2"
)

func TestCircuitbreaker_Execute(t *testing.T) {
	t.Run("returns result on success", func(t *testing.T) {
		cb := NewCB[string]("test-success")

		got, err := cb.Execute(func() (string, error) {
			return "ok", nil
		})
		if err != nil {
			t.Fatalf("Execute() unexpected error: %v", err)
		}
		if got != "ok" {
			t.Errorf("Execute() = %q; want %q", got, "ok")
		}
	})

	t.Run("propagates error from fn", func(t *testing.T) {
		cb := NewCB[string]("test-err")
		wantErr := errors.New("boom")

		got, err := cb.Execute(func() (string, error) {
			return "", wantErr
		})
		if !errors.Is(err, wantErr) {
			t.Errorf("Execute() error = %v; want %v", err, wantErr)
		}
		if got != "" {
			t.Errorf("Execute() = %q; want empty string", got)
		}
	})

	t.Run("trips open after 3 consecutive failures", func(t *testing.T) {
		cb := NewCB[string]("test-trip")
		failErr := errors.New("fail")

		for i := 0; i < 3; i++ {
			_, err := cb.Execute(func() (string, error) {
				return "", failErr
			})
			if !errors.Is(err, failErr) {
				t.Fatalf("call %d: Execute() error = %v; want %v", i+1, err, failErr)
			}
		}

		called := false
		_, err := cb.Execute(func() (string, error) {
			called = true
			return "should-not-run", nil
		})
		if !errors.Is(err, gobreaker.ErrOpenState) {
			t.Errorf("4th call: Execute() error = %v; want %v", err, gobreaker.ErrOpenState)
		}
		if called {
			t.Error("4th call: fn should not have been called when circuit is open")
		}
	})
}
