package server

import (
	"context"
	"testing"

	"davidkaj.de/kantan/internal/testutil"
)

func TestGetString(t *testing.T) {
	t.Run("returns env var trimmed when set", func(t *testing.T) {
		t.Setenv("TEST_GET_STRING", "  hello  ")
		if got := getString("TEST_GET_STRING", "fallback"); got != "hello" {
			t.Errorf("getString() = %q; want %q", got, "hello")
		}
	})

	t.Run("returns fallback when unset or whitespace", func(t *testing.T) {
		t.Setenv("TEST_GET_STRING", "   ")
		if got := getString("TEST_GET_STRING", "fallback"); got != "fallback" {
			t.Errorf("getString() = %q; want %q", got, "fallback")
		}
	})
}

func TestGetInt(t *testing.T) {
	t.Run("returns parsed int when valid", func(t *testing.T) {
		t.Setenv("TEST_GET_INT", " 42 ")
		if got := getInt("TEST_GET_INT", 10); got != 42 {
			t.Errorf("getInt() = %d; want 42", got)
		}
	})

	t.Run("returns fallback when invalid or unset", func(t *testing.T) {
		t.Setenv("TEST_GET_INT", "not-a-number")
		if got := getInt("TEST_GET_INT", 10); got != 10 {
			t.Errorf("getInt() = %d; want 10", got)
		}
	})
}

func TestPersistenceInMemory(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("ARTIST_CACHE_SIZE", "50")

	p := persistence(context.Background())
	if p == nil {
		t.Fatal("persistence() returned nil")
	}
	p.Close()
}

func TestFeedServerConfig_Close(t *testing.T) {
	mockPers := &testutil.MockPersistence{}
	cfg := &FeedServerConfig{
		persistence: mockPers,
	}

	cfg.Close()

	if mockPers.CloseCalls != 1 {
		t.Errorf("CloseCalls = %d; want 1", mockPers.CloseCalls)
	}
}
