package server

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"nihas101.de/kantan/internal/persistance"
	"nihas101.de/kantan/internal/sources"
)

type RssServerConfig struct {
	baseUrl     string
	port        int
	persistance persistance.Persistance
	gelbooru    *sources.Gelbooru
}

func LoadFromEnvFile() *RssServerConfig {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}

	baseUrl := getString("BASE_URL", "localhost")
	port := getInt("PORT", 24454)

	persistance := getPersistance()
	gelbooru := getGelbooru()

	return &RssServerConfig{
		baseUrl:     baseUrl,
		port:        port,
		persistance: persistance,
		gelbooru:    gelbooru,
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

func getPersistance() persistance.Persistance {
	dataBaseUrl := getString("DATABASE_URL", "")
	cacheSize := getInt("ARTIST_CACHE_SIZE", 200)

	if dataBaseUrl == "" {
		log.Print("Using in-memory cache")
		return persistance.NewInMemory(cacheSize)
	} else {
		log.Print("Using sqlite cache")
		return persistance.NewSqlite(dataBaseUrl, cacheSize)
	}
}

func getGelbooru() *sources.Gelbooru {
	apiKey := getString("GELBOORU_API_KEY", "")
	userId := getString("GELBOORU_USER_ID", "")
	fetchLimit := getInt("GELBOORU_FETCH_LIMIT", 20)
	updateIntervalMinutes := getInt("UPDATE_INTERVAL_MINUTES", 10)

	return sources.NewGelbooru(apiKey, userId, fetchLimit, updateIntervalMinutes)
}
