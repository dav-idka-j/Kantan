package gelbooru

import (
	"log"
	"strconv"
	"time"

	"davidkaj.de/kantan/internal/common"
	pers "davidkaj.de/kantan/internal/persistence"
)

const GELBOORU_FEED_TYPE = "gelbooru:"

// TODO: Add tests
type gelbooruFeed struct {
	Slug           string   `json:"slug,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	Title          string   `json:"title,omitempty"`
	MinScore       int      `json:"min-score,omitempty"`
	persistence    pers.Persistence
	circuitbreaker *common.Circuitbreaker[*GelbooruResponse]
	requestFactory GelbooruRequestFactory
}

func (feed *gelbooruFeed) feedId() string {
	return GELBOORU_FEED_TYPE + feed.Slug
}

// TODO: This is not good design, this should be a constructor instead and wrap gelbooruFeed in something new
func (feed *gelbooruFeed) InitFeed(
	persistence pers.Persistence,
	circuitbreaker *common.Circuitbreaker[*GelbooruResponse],
	requestFactory GelbooruRequestFactory,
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

func (feed gelbooruFeed) FeedTitle() string {
	return feed.Title
}

func (feed gelbooruFeed) FeedText() string {
	return feed.Title
}

func (feed gelbooruFeed) FeedSlug() string {
	return feed.Slug
}

func (feed gelbooruFeed) FetchPosts(apiKey string, userId string, limit int) {
	log.Printf("[gelbooru] Fetching: %v", feed.Slug)
	var tags []string
	tags = append(tags, feed.Tags[:]...)

	if feed.MinScore > 0 {
		// TODO: This triggers a cloudflare challenge
		tags = append(tags, "score:>"+strconv.Itoa(feed.MinScore))
	}

	// TODO: Add tags to exclude

	request, reqBuildErr := feed.requestFactory.NewRequest(apiKey, userId, limit, tags)
	if reqBuildErr != nil {
		log.Printf("[%s] Failed to fetch new posts from gelbooru for feed: %v", feed.Title, reqBuildErr)
		return
	}

	response, reqErr := feed.circuitbreaker.Execute(request.execute)
	if reqErr != nil {
		log.Printf("[%s] Failed to fetch new posts from gelbooru for feed: %v", feed.Title, reqErr)
		return
	}

	for _, gp := range response.Post {
		data := make(map[string]string)
		data[TITLE] = gp.Title
		data[SAMPLE_URL] = gp.SampleUrl
		data[TAGS] = gp.Tags
		data[CREATOR_NAME] = feed.Slug
		data[CREATOR_ID] = strconv.Itoa(gp.CreatorId)

		parsedTime, parseErr := time.Parse(time.RubyDate, gp.CreatedAt)
		if parseErr != nil {
			log.Printf("Failed to parse CreatedAt: %v (%s)", parseErr, gp.CreatedAt)
		}
		ip := pers.NewDatabasePost(
			strconv.Itoa(gp.Id),
			feed.feedId(),
			parsedTime,
			data,
		)
		persistErr := feed.persistence.Persist(*ip) // TODO: Batch this instead of Persisting every single post by itself
		if persistErr != nil {
			log.Printf("Failed to persist post %v: %v", ip.Id, persistErr)
		}
	}
}
