package rule34

import (
	"log"
	"strconv"
	"time"

	"nihas101.de/kantan/internal/persistence"
)

const RULE34_FEED_TYPE = "rule34:"

// TODO: Add tests
type rule34Feed struct {
	FeedSlug        string `json:"feed-slug,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	FeedDescription string `json:"feed-description,omitempty"`
	MinScore        int    `json:"min-score,omitempty"`
	persistance     persistence.Persistence
}

func (feed *rule34Feed) feedId() string {
	return RULE34_FEED_TYPE + feed.FeedSlug
}

func (feed *rule34Feed) InitFeed(persistance persistence.Persistence) error {
	feed.persistance = persistance
	feedId := feed.feedId()
	internalFeed := persistence.NewInternalFeed(feedId, feed.FeedDescription, time.Now())
	createErr := feed.persistance.Create(*internalFeed)
	if createErr != nil {
		return createErr
	}

	return nil
}

var TITLE string = "Title"
var SAMPLE_URL string = "SampleUrl"
var TAGS string = "Tags"
var CREATOR_NAME string = "Creator"
var CREATOR_ID string = "CreatorId"

func (feed rule34Feed) FetchPosts(apiKey string, userId string, limit int) {
	var tags []string
	tags = append(tags, feed.Tags[:]...)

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
