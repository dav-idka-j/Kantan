package server

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"nihas101.de/kantan/internal/common"
	gelb "nihas101.de/kantan/internal/gelbooru"
	persist "nihas101.de/kantan/internal/persistence"
	r34 "nihas101.de/kantan/internal/rule34"
)

// TODO: Add tests

type FeedServerConfig struct {
	baseUrl        string
	port           int
	persistence    persist.Persistence
	Registry       common.Registry
	UpdateInterval time.Duration
}

func LoadFromEnvFile() *FeedServerConfig {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}

	baseUrl := getString("BASE_URL", "localhost")
	port := getInt("PORT", 24454)
	updateInterval := getString("UPDATE_INTERVAL", "10m")
	parsedUpdateInterval, parsedErr := time.ParseDuration(updateInterval)
	if parsedErr != nil {
		log.Printf("Failed to parse duration '%v', falling back to 10m", updateInterval)
		parsedUpdateInterval = time.Minute * 10
	}
	if parsedUpdateInterval <= time.Minute*5 {
		log.Printf("Duration '%v' is smaller then minimum of 5m, falling back to 5m", updateInterval)
		parsedUpdateInterval = time.Minute * 5
	}

	persistence := persistence(context.Background())
	registry := common.NewRegistry()

	gelbooru := gelbooru(persistence, parsedUpdateInterval)
	registry.AddSource(gelbooru)

	rule34 := rule34(persistence, parsedUpdateInterval)
	registry.AddSource(rule34)

	return &FeedServerConfig{
		baseUrl:        baseUrl,
		port:           port,
		persistence:    persistence,
		Registry:       *registry,
		UpdateInterval: parsedUpdateInterval,
	}

}

func (c *FeedServerConfig) Close() {
	c.persistence.Close()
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

func persistence(ctx context.Context) persist.Persistence {
	dataBaseUrl := getString("DATABASE_URL", "")
	cacheSize := getInt("ARTIST_CACHE_SIZE", 200)

	if dataBaseUrl == "" {
		log.Print("Using in-memory cache")
		return persist.NewInMemory(cacheSize)
	} else {
		log.Print("Using sqlite cache")
		return persist.NewSqlite(dataBaseUrl, cacheSize, ctx)
	}
}

func gelbooru(persistence persist.Persistence, updateInterval time.Duration) common.FeedSource {
	apiKey := getString("GELBOORU_API_KEY", "")
	userId := getString("GELBOORU_USER_ID", "")
	fetchLimit := getInt("GELBOORU_FETCH_LIMIT", 20)

	return gelb.NewGelbooru(apiKey, userId, fetchLimit, updateInterval, persistence)
}

func rule34(persistence persist.Persistence, updateInterval time.Duration) common.FeedSource {
	apiKey := getString("RULE34_API_KEY", "")
	userId := getString("RULE34_USER_ID", "")
	fetchLimit := getInt("RULE34_FETCH_LIMIT", 20)

	return r34.NewRule34(apiKey, userId, fetchLimit, updateInterval, persistence)
}
