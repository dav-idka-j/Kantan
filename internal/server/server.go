package server

import (
	"context"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/alitto/pond/v2"
	renderedfeed "nihas101.de/kantan/internal/rendered_feed"
	"nihas101.de/kantan/internal/scheduler"
)

// https://kevincox.ca/2022/05/06/rss-feed-best-practices/

// TODO: Add tests

type FeedServer interface {
	Start()
}

type feedServer struct {
	feedServerConfig *FeedServerConfig
	workerPool       pond.Pool
}

func NewServer(config *FeedServerConfig) FeedServer {
	return &feedServer{
		feedServerConfig: config,
		workerPool:       pond.NewPool(2), // TODO: Make this configurable
	}
}

func (server *feedServer) Start() {
	defer server.feedServerConfig.Close()

	limiter := scheduler.NewRateLimiter(server.workerPool)
	defer limiter.Close()

	for _, source := range server.feedServerConfig.Registry.GetSources() {
		go source.ScheduleFeeds(limiter, context.Background())
	}

	port := server.feedServerConfig.port
	baseUrl := server.feedServerConfig.baseUrl
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		server.baseHandler(w, r)
	})

	mux.HandleFunc("GET /opml", func(w http.ResponseWriter, r *http.Request) {
		server.opmlHandler(w, r)
	})

	mux.HandleFunc("GET /rss/{source}/{name}", func(w http.ResponseWriter, r *http.Request) {
		server.rssHandler(w, r)
	})
	mux.HandleFunc("GET /atom/{source}/{name}", func(w http.ResponseWriter, r *http.Request) {
		server.atomHandler(w, r)
	})

	log.Printf("Listening on http://%s:%d", baseUrl, port)
	log.Fatal(http.ListenAndServe(":"+strconv.Itoa(port), mux))
}

var CONTENT_TYPE = "Content-Type"
var CACHE_CONTROL = "Cache-Control"
var RSS_FEED_MIME_TYPE = "application/rss+xml; charset=utf-8"
var ATOM_FEED_MIME_TYPE = "application/atom+xml; charset=utf-8"

func (server *feedServer) baseHandler(w http.ResponseWriter, r *http.Request) {
	html := NewHtmlRenderer(
		server.feedServerConfig.baseUrl,
		server.feedServerConfig.port,
		server.feedServerConfig.Registry.GetSources(),
	)
	html.RenderBase(w, r)
}

func (server *feedServer) opmlHandler(w http.ResponseWriter, r *http.Request) {
	html := NewOpmlRenderer(
		server.feedServerConfig.baseUrl,
		server.feedServerConfig.port,
		server.feedServerConfig.Registry.GetSources(),
	)
	html.RenderOpml(w, r)
}

func (server *feedServer) rssHandler(w http.ResponseWriter, r *http.Request) {
	feed := server.getPosts(w, r)
	if feed == nil {
		return
	}

	w.Header().Set(CONTENT_TYPE, RSS_FEED_MIME_TYPE)

	maxAge := int(math.Ceil(server.feedServerConfig.UpdateInterval.Seconds()))
	w.Header().Set(CACHE_CONTROL, "public, max-age="+strconv.Itoa(maxAge))

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(feed.Rss()))
}

func (server *feedServer) atomHandler(w http.ResponseWriter, r *http.Request) {
	feed := server.getPosts(w, r)
	if feed == nil {
		return
	}

	w.Header().Set(CONTENT_TYPE, ATOM_FEED_MIME_TYPE)

	maxAge := int(math.Ceil(server.feedServerConfig.UpdateInterval.Seconds()))
	w.Header().Set(CACHE_CONTROL, "public, max-age="+strconv.Itoa(maxAge))

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(feed.Atom()))
}

func (server *feedServer) getPosts(w http.ResponseWriter, r *http.Request) renderedfeed.RenderedFeed {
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

	feedSource := server.feedServerConfig.Registry.GetSource(source)
	if feedSource == nil {
		http.Error(w, "unknown source '"+source+"'", http.StatusBadRequest)
		return nil
	}

	feed, feedErr := feedSource.GetFeed(source + ":" + name)
	if feedErr != nil {
		http.Error(w, "unknown feed '"+source+":"+name+"'", http.StatusBadRequest)
		return nil
	}

	posts, postsErr := feedSource.GetPosts(source + ":" + name)
	if postsErr != nil {
		http.Error(w, "could not find feed '"+source+":"+name+"'", http.StatusInternalServerError)
		return nil
	}

	renderedFeed := renderedfeed.NewRenderedFeed(*feed, posts)

	return renderedFeed
}
