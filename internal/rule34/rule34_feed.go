package rule34

import (
	"encoding/json"
	"log"
	"os"
	"strconv"
	"time"

	"nihas101.de/kantan/internal/persistence"
)

const RULE34_FEED_TYPE = "rule34:"

// TODO: Add tests
type rule34Feed struct {
	FeedSlug        string `json:"FEED_SLUG,omitempty"`
	Rule34Tag       string `json:"TAG,omitempty"`
	FeedDescription string `json:"FEED_DESCRIPTION,omitempty"`
	MinScore        int    `json:"MIN_SCORE,omitempty"`
	persistance     persistence.Persistence
}

func (feed *rule34Feed) feedId() string {
	return RULE34_FEED_TYPE + feed.FeedSlug
}

func ParseRule34Feed(rule34FeedPath string, persistance persistence.Persistence) (*rule34Feed, error) {
	data, readFileErr := os.ReadFile(rule34FeedPath)
	if readFileErr != nil {
		return nil, readFileErr
	}

	var r34 rule34Feed
	unmashalErr := json.Unmarshal([]byte(data), &r34)
	if unmashalErr != nil {
		return nil, unmashalErr
	}

	r34.persistance = persistance
	feedId := r34.feedId()
	feed := persistence.NewInternalFeed(feedId, r34.FeedDescription, time.Now())
	createErr := r34.persistance.Create(*feed)
	if createErr != nil {
		return nil, createErr
	}

	return &r34, nil
}

var TITLE string = "Title"
var SAMPLE_URL string = "SampleUrl"
var TAGS string = "Tags"
var CREATOR_NAME string = "Creator"
var CREATOR_ID string = "CreatorId"

func (feed rule34Feed) FetchPosts(apiKey string, userId string, limit int) {
	var tags []string
	tags = append(tags, feed.Rule34Tag)

	if feed.MinScore > 0 {
		// TODO: This triggers a cloudflare challange
		tags = append(tags, "score:>"+strconv.Itoa(feed.MinScore))
	}

	// TODO: Add tags to exclude

	request := NewRule34Request(apiKey, userId, limit, tags)
	response, reqErr := request.execute()
	if reqErr != nil {
		log.Printf("[%s] Failed to fetch new posts from rule34 for feed: %v", feed.FeedDescription, reqErr)
		return
	}

	// TODO: Remove after done with debugging
	//log.Printf("Response: %v", response)

	for _, r34p := range response.Posts {
		data := make(map[string]string)
		data[TITLE] = strconv.Itoa(r34p.Id)
		data[SAMPLE_URL] = r34p.SampleUrl
		data[TAGS] = r34p.Tags
		data[CREATOR_NAME] = feed.FeedSlug
		data[CREATOR_ID] = r34p.Owner
		// TODO: Add/Remove data as it makes sense
		ip := persistence.NewDatabasePost(
			strconv.Itoa(r34p.Id),
			feed.feedId(),
			time.Now(),
			data,
		)
		persistErr := feed.persistance.Persist(*ip) // TODO: Batch this instead of Persisting every single post by itself
		if persistErr != nil {
			log.Printf("Failed to persist post %v: %v", ip.Id, persistErr)
		}
	}
}
