package gelbooru

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestNewGelbooruRequest(t *testing.T) {
	t.Run("includes auth params when apiKey and userId are provided", func(t *testing.T) {
		req, err := NewGelbooruRequest("my-key", "my-user", 20, []string{"tag1", "tag2"})
		if err != nil {
			t.Fatalf("NewGelbooruRequest() unexpected error: %v", err)
		}

		gr, ok := req.(*gelbooruRequest)
		if !ok {
			t.Fatalf("expected *gelbooruRequest, got %T", req)
		}

		q := gr.url.Query()
		if q.Get("page") != "dapi" || q.Get("s") != "post" || q.Get("q") != "index" || q.Get("json") != "1" {
			t.Errorf("unexpected base query params: %v", q)
		}
		if q.Get("limit") != "20" {
			t.Errorf("limit = %q; want %q", q.Get("limit"), "20")
		}
		if q.Get("tags") != "tag1 tag2" {
			t.Errorf("tags = %q; want %q", q.Get("tags"), "tag1 tag2")
		}
		if q.Get("api_key") != "my-key" {
			t.Errorf("api_key = %q; want %q", q.Get("api_key"), "my-key")
		}
		if q.Get("user_id") != "my-user" {
			t.Errorf("user_id = %q; want %q", q.Get("user_id"), "my-user")
		}
	})

	t.Run("omits auth params when apiKey or userId is empty", func(t *testing.T) {
		req, err := NewGelbooruRequest("", "my-user", 10, []string{"tag1"})
		if err != nil {
			t.Fatalf("NewGelbooruRequest() unexpected error: %v", err)
		}

		gr := req.(*gelbooruRequest)
		q := gr.url.Query()
		if q.Has("api_key") || q.Has("user_id") {
			t.Errorf("expected auth params to be omitted, got api_key=%q user_id=%q", q.Get("api_key"), q.Get("user_id"))
		}
	})
}

func TestGelbooruRequest_Execute(t *testing.T) {
	t.Run("returns parsed response on 200 OK", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"@attributes":{"limit":10,"offset":0,"count":1},"post":[{"id":42,"tags":"tag1"}]}`))
		}))
		defer srv.Close()

		u, err := url.Parse(srv.URL)
		if err != nil {
			t.Fatalf("url.Parse() error: %v", err)
		}

		req := &gelbooruRequest{url: u}
		resp, err := req.execute()
		if err != nil {
			t.Fatalf("execute() unexpected error: %v", err)
		}
		if len(resp.Post) != 1 || resp.Post[0].Id != 42 {
			t.Errorf("unexpected response: %+v", resp)
		}
	})

	t.Run("returns error on non-200 status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		u, _ := url.Parse(srv.URL)
		req := &gelbooruRequest{url: u}

		resp, err := req.execute()
		if err == nil {
			t.Fatal("execute() error = nil; want error")
		}
		if resp != nil {
			t.Errorf("execute() resp = %+v; want nil", resp)
		}
	})

	t.Run("returns error on invalid JSON body", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{invalid-json`))
		}))
		defer srv.Close()

		u, _ := url.Parse(srv.URL)
		req := &gelbooruRequest{url: u}

		resp, err := req.execute()
		if err == nil {
			t.Fatal("execute() error = nil; want error")
		}
		if resp != nil {
			t.Errorf("execute() resp = %+v; want nil", resp)
		}
	})

	t.Run("returns error when HTTP request fails", func(t *testing.T) {
		u, _ := url.Parse("http://127.0.0.1:0")
		req := &gelbooruRequest{url: u}

		resp, err := req.execute()
		if err == nil {
			t.Fatal("execute() error = nil; want error")
		}
		if resp != nil {
			t.Errorf("execute() resp = %+v; want nil", resp)
		}
	})
}
