package server

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"strings"

	renderedfeed "nihas101.de/kantan/internal/rendered_feed"
	"nihas101.de/kantan/internal/scheduler"
)

// TODO: Add tests

type RssServer interface {
	Start()
}

type rssServer struct {
	rssServerConfig *RssServerConfig
}

// TODO: add watchdog and update if changes occurr?
func NewServer(config *RssServerConfig) RssServer {
	return &rssServer{
		rssServerConfig: config,
	}
}

func (server *rssServer) Start() {
	// TODO: Add simple frontend for testing rss feeds

	// TODO: All the logic goes here for creating the endpoint for all the rss feeds
	limiter := scheduler.NewRateLimiter()

	for _, source := range server.rssServerConfig.Registry.Sources() {
		// TODO: We should consider using a worker pool here as well in the future
		go source.ScheduleFeeds(limiter, context.Background())
	}

	port := server.rssServerConfig.port
	baseUrl := server.rssServerConfig.baseUrl
	mux := http.NewServeMux()

	// TODO: Handler for simple frontend (and also one per source)

	mux.HandleFunc("GET /rss/{source}/{name}", func(w http.ResponseWriter, r *http.Request) {
		server.rssHandler(w, r)
	})
	mux.HandleFunc("GET /atom/{source}/{name}", func(w http.ResponseWriter, r *http.Request) {
		server.atomHandler(w, r)
	})

	log.Printf("Listening on http://%s:%d", baseUrl, port)
	log.Fatal(http.ListenAndServe(":"+strconv.Itoa(port), mux))
}

func (server *rssServer) rssHandler(w http.ResponseWriter, r *http.Request) {
	feed := server.getPosts(w, r)
	if feed == nil {
		return
	}

	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300") // TODO: Is this correct?
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(feed.Rss()))
}

func (server *rssServer) atomHandler(w http.ResponseWriter, r *http.Request) {
	feed := server.getPosts(w, r)
	if feed == nil {
		return
	}

	w.Header().Set("Content-Type", "application/atom+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300") // TODO: Is this correct?
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(feed.Atom()))
}

// TODO: Move to own file
func (server *rssServer) getPosts(w http.ResponseWriter, r *http.Request) renderedfeed.RenderedFeed {
	source := r.PathValue("source")
	if source == "" || strings.ContainsAny(source, `/\`) {
		http.Error(w, "invalid source", http.StatusBadRequest)
		return nil
	}

	name := r.PathValue("name")
	if name == "" || strings.ContainsAny(name, `/\`) {
		http.Error(w, "invalid feed name", http.StatusBadRequest)
		return nil
	}

	feedSource := server.rssServerConfig.Registry.GetSource(source)
	if feedSource == nil {
		http.Error(w, "unknown feed '"+source+":"+name+"'", http.StatusBadRequest)
		return nil
	}

	feed, feedErr := feedSource.GetFeed(source + ":" + name)
	if feedErr != nil {
		http.Error(w, "unknown feed '"+source+":"+name+"'", http.StatusBadRequest)
		return nil
	}

	// TODO: source should decide which source we take here instead of hardcoding gelbooru
	posts, postsErr := feedSource.GetPosts(source + ":" + name)
	if postsErr != nil {
		http.Error(w, "could not find feed '"+source+":"+name+"'", http.StatusInternalServerError)
		return nil
	}

	renderedFeed := renderedfeed.NewRenderedFeed(*feed, posts)

	return renderedFeed
}
