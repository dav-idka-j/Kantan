package rule34

import (
	"log"
	"strconv"
	"time"

	"davidkaj.de/kantan/internal/common"
	pers "davidkaj.de/kantan/internal/persistence"
)

const RULE34_FEED_TYPE = "rule34:"

// TODO: Add tests
type rule34Feed struct {
	Slug           string   `json:"slug,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	Title          string   `json:"title,omitempty"`
	MinScore       int      `json:"min-score,omitempty"`
	persistence    pers.Persistence
	circuitbreaker *common.Circuitbreaker[*Rule34Response]
	requestFactory Rule34RequestFactory
}

func (feed *rule34Feed) feedId() string {
	return RULE34_FEED_TYPE + feed.Slug
}

// TODO: This is not good design, this should be a constructor instead and wrap rule34Feed in something new
func (feed *rule34Feed) InitFeed(
	persistence pers.Persistence,
	circuitbreaker *common.Circuitbreaker[*Rule34Response],
	requestFactory Rule34RequestFactory,
) error {
	feed.persistence = persistence
	feed.circuitbreaker = circuitbreaker
	feed.requestFactory = requestFactory

	feedId := feed.feedId()
	internalFeed := pers.NewDatabaseFeed(feedId, feed.Title, time.Now())
	createErr := feed.persistence.Create(*internalFeed)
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

func (feed rule34Feed) FeedTitle() string {
	return feed.Title
}

func (feed rule34Feed) FeedText() string {
	return feed.Title
}

func (feed rule34Feed) FeedSlug() string {
	return feed.Slug
}

func (feed rule34Feed) FetchPosts(apiKey string, userId string, limit int) {
	log.Printf("[rule34] Fetching: %v", feed.Slug)
	var tags []string
	tags = append(tags, feed.Tags[:]...)

	if feed.MinScore > 0 {
		tags = append(tags, "score:>"+strconv.Itoa(feed.MinScore))
	}

	// TODO: Add tags to exclude

	request, reqBuildErr := feed.requestFactory.NewRequest(apiKey, userId, limit, tags)
	if reqBuildErr != nil {
		log.Printf("[%s] Failed to fetch new posts from rule34 for feed: %v", feed.Title, reqBuildErr)
		return
	}

	response, reqErr := feed.circuitbreaker.Execute(request.execute)
	if reqErr != nil {
		log.Printf("[%s] Failed to fetch new posts from rule34 for feed: %v", feed.Title, reqErr)
		return
	}

	for _, r34p := range response.Posts {
		data := make(map[string]string)
		data[TITLE] = strconv.Itoa(r34p.Id)
		data[SAMPLE_URL] = r34p.SampleUrl
		data[TAGS] = r34p.Tags
		data[CREATOR_NAME] = feed.Slug
		data[CREATOR_ID] = r34p.Owner
		// TODO: Add/Remove data as it makes sense
		ip := pers.NewDatabasePost(
			strconv.Itoa(r34p.Id),
			feed.feedId(),
			time.Now(),
			data,
		)
		persistErr := feed.persistence.Persist(*ip) // TODO: Batch this instead of Persisting every single post by itself
		if persistErr != nil {
			log.Printf("Failed to persist post %v: %v", ip.Id, persistErr)
		}
	}
}
