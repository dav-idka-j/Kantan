package server

import (
	"context"
	"log"
	"net/http"
	"strconv"

	"nihas101.de/kantan/internal/scheduler"
)

type RssServer struct {
	rssServerConfig *RssServerConfig
}

// TODO: add watchdog and update if changes occurr?
func NewServer(config *RssServerConfig) *RssServer {
	return &RssServer{
		rssServerConfig: config,
	}
}

func (server *RssServer) Start() {
	// TODO: Add simple frontend for testing rss feeds

	// TODO: All the logic goes here for creating the endpoint for all the rss feeds
	limiter := scheduler.NewRateLimiter()
	server.rssServerConfig.gelbooru.ScheduleFeeds(limiter, context.Background())

	port := server.rssServerConfig.port
	baseUrl := server.rssServerConfig.baseUrl
	log.Printf("Listening on http://%s:%d", baseUrl, port)
	log.Fatal(http.ListenAndServe(":"+strconv.Itoa(port), nil))
}
