package gelbooru

import (
	"encoding/json"
	"log"
	"os"
	"strconv"
	"time"

	"nihas101.de/kantan/internal/persistence"
)

const GELBOORU_FEED_TYPE = "gelbooru:"

// TODO: Add tests

type gelbooruFeed struct {
	FeedSlug        string `json:"FEED_SLUG,omitempty"`
	GelbooruTag     string `json:"TAG,omitempty"`
	FeedDescription string `json:"FEED_DESCRIPTION,omitempty"`
	MinScore        int    `json:"MIN_SCORE,omitempty"`
	persistance     persistence.Persistence
}

func (feed *gelbooruFeed) feedId() string {
	return GELBOORU_FEED_TYPE + feed.FeedSlug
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
	feed := persistence.NewInternalFeed(feedId, gf.FeedDescription, time.Now())
	createErr := gf.persistance.Create(*feed)
	if createErr != nil {
		return nil, createErr
	}

	return &gf, nil
}

var TITLE string = "Title"
var SAMPLE_URL string = "SampleUrl"
var TAGS string = "Tags"
var CREATOR_NAME string = "Creator"
var CREATOR_ID string = "CreatorId"

func (feed gelbooruFeed) FetchPosts(apiKey string, userId string, limit int) {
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
		log.Printf("[%s] Failed to fetch new posts from gelbooru for feed: %v", feed.FeedDescription, reqErr)
		return
	}

	// TODO: Remove after done with debugging
	//log.Printf("Response: %v", response)

	for _, gp := range response.Post {
		data := make(map[string]string)
		data[TITLE] = gp.Title
		data[SAMPLE_URL] = gp.SampleUrl
		data[TAGS] = gp.Tags
		data[CREATOR_NAME] = feed.FeedSlug
		data[CREATOR_ID] = strconv.Itoa(gp.CreatorId)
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
