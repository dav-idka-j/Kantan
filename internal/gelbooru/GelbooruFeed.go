package gelbooru

import (
	"encoding/json"
	"log"
	"os"
	"strconv"
)

type GelbooruFeed struct {
	ArtistName  string `json:"ARTIST_NAME,omitempty"`
	GelbooruTag string `json:"GELBOORU_TAG,omitempty"`
	IconUrl     string `json:"ICON_URL,omitempty"`
	FeedTitle   string `json:"FEED_TITLE,omitempty"`
	MinScore    int    `json:"MIN_SCORE,omitempty"`
}

func ParseGelbooruFeed(gelbooruFeedPath string) (*GelbooruFeed, error) {
	data, readFileErr := os.ReadFile(gelbooruFeedPath)
	if readFileErr != nil {
		return nil, readFileErr
	}

	var gf GelbooruFeed
	err := json.Unmarshal([]byte(data), &gf)
	if err != nil {
		return nil, err
	}

	return &gf, nil
}

func (feed GelbooruFeed) fetchGelbooruPosts(apiKey string, userId string, limit int) {
	var tags []string
	tags = append(tags, feed.GelbooruTag)

	if feed.MinScore > 0 {
		// TODO: This triggers a cloudflare challange
		tags = append(tags, "score:>"+strconv.Itoa(feed.MinScore))
	}

	// TODO: Add tags to exclude

	request := NewGelbooruRequest(apiKey, userId, limit, tags)
	response, reqErr := request.execute()
	if reqErr != nil {
		log.Printf("[%s] Failed to fetch new posts from gelbooru for feed: %v", feed.FeedTitle, reqErr)
		return
	}

	// TODO: Handle the response by saving it to the cache
	log.Printf("Response: %v", response)
}
