package gelbooru

import (
	"encoding/json"
	"log"
	"os"
	"strconv"
	"time"

	"nihas101.de/kantan/internal/persistence"
)

const gelbooruFeedType = "gelbooru:"

// TODO: Add tests
type GelbooruFeed interface {
	FetchGelbooruPosts(apiKey string, userId string, limit int)
	GetGelbooruPosts() ([]persistence.FeedPost, error)
}

type gelbooruFeed struct {
	ArtistName  string `json:"ARTIST_NAME,omitempty"`
	GelbooruTag string `json:"GELBOORU_TAG,omitempty"`
	IconUrl     string `json:"ICON_URL,omitempty"` // TODO: Needed?
	FeedTitle   string `json:"FEED_TITLE,omitempty"`
	MinScore    int    `json:"MIN_SCORE,omitempty"`
	persistance persistence.Persistence
}

func (feed *gelbooruFeed) feedId() string {
	return gelbooruFeedType + feed.ArtistName
}

func ParseGelbooruFeed(gelbooruFeedPath string, persistance persistence.Persistence) (*gelbooruFeed, error) {
	data, readFileErr := os.ReadFile(gelbooruFeedPath)
	if readFileErr != nil {
		return nil, readFileErr
	}

	var gf gelbooruFeed
	unmashalErr := json.Unmarshal([]byte(data), &gf)
	if unmashalErr != nil {
		return nil, unmashalErr
	}

	gf.persistance = persistance
	feedId := gf.feedId()
	feed := persistence.NewInternalFeed(feedId, gf.FeedTitle, time.Now())
	createErr := gf.persistance.Create(*feed)
	if createErr != nil {
		return nil, createErr
	}

	return &gf, nil
}

func (feed gelbooruFeed) FetchGelbooruPosts(apiKey string, userId string, limit int) {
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

	// TODO: Remove after done with debugging
	//log.Printf("Response: %v", response)

	for _, gp := range response.Post {
		data := make(map[string]string)
		data["Title"] = gp.Title
		data["SampleUrl"] = gp.SampleUrl
		data["Tags"] = gp.Tags
		// TODO: Add/Remove data as it makes sense

		parsedTime, parseErr := time.Parse(time.RubyDate, gp.CreatedAt)
		if parseErr != nil {
			log.Printf("Failed to parse CreatedAt: %v (%s)", parseErr, gp.CreatedAt)
		}
		ip := persistence.NewDatabasePost(
			strconv.Itoa(gp.Id),
			feed.feedId(),
			parsedTime,
			data,
		)
		persistErr := feed.persistance.Persist(*ip) // TODO: Batch this instead of Persisting every single post by itself
		if persistErr != nil {
			log.Printf("Failed to persist post %v: %v", ip.Id, persistErr)
		}
	}
}

func (feed gelbooruFeed) GetGelbooruPosts() ([]persistence.FeedPost, error) {
	ips, err := feed.persistance.GetPosts(feed.feedId())
	if err != nil {
		return nil, err
	}

	gps := make([]persistence.FeedPost, 0, 200) // TODO: Make this dependent on the cache size
	for _, ip := range ips {
		gps = append(gps, NewGelbooruPost(ip))
	}

	return gps, nil
}
