package server

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"nihas101.de/kantan/internal/feed"
	gelb "nihas101.de/kantan/internal/gelbooru"
	persist "nihas101.de/kantan/internal/persistence"
)

// TODO: Add tests

type RssServerConfig struct {
	baseUrl     string
	port        int
	persistence persist.Persistence
	Registry    feed.Registry
}

func LoadFromEnvFile() *RssServerConfig {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}

	baseUrl := getString("BASE_URL", "localhost")
	port := getInt("PORT", 24454)

	persistence := persistence() // TODO: Call persistence.Close() at some point on clean up
	registry := feed.NewRegistry()

	gelbooru := gelbooru(persistence)
	registry.AddSource(gelbooru)

	return &RssServerConfig{
		baseUrl:     baseUrl,
		port:        port,
		persistence: persistence,
		Registry:    *registry,
	}

}

func getString(key string, fallback string) string {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return fallback
	} else {
		return s
	}
}

func getInt(key string, fallback int) int {
	s := os.Getenv(key)
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return fallback
	} else {
		return n
	}
}

func persistence() persist.Persistence {
	dataBaseUrl := getString("DATABASE_URL", "")
	cacheSize := getInt("ARTIST_CACHE_SIZE", 200)

	if dataBaseUrl == "" {
		log.Print("Using in-memory cache")
		return persist.NewInMemory(cacheSize)
	} else {
		log.Print("Using sqlite cache")
		return persist.NewSqlite(dataBaseUrl, cacheSize)
	}
}

func gelbooru(persistence persist.Persistence) feed.FeedSource {
	apiKey := getString("GELBOORU_API_KEY", "")
	userId := getString("GELBOORU_USER_ID", "")
	fetchLimit := getInt("GELBOORU_FETCH_LIMIT", 20)
	updateIntervalMinutes := getInt("UPDATE_INTERVAL_MINUTES", 10)

	return gelb.NewGelbooru(apiKey, userId, fetchLimit, updateIntervalMinutes, persistence)
}
