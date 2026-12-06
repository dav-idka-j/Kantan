package gelbooru

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TODO: Add tests

type GelbooruRequest interface {
	execute() (*GelbooruResponse, error)
}

type GelbooruRequestFactory interface {
	NewRequest(apiKey string, userId string, limit int, tags []string) (GelbooruRequest, error)
}

type gelbooruRequestFactory struct{}

func (f *gelbooruRequestFactory) NewRequest(apiKey string, userId string, limit int, tags []string) (GelbooruRequest, error) {
	return NewGelbooruRequest(apiKey, userId, limit, tags)
}

type gelbooruRequest struct {
	url *url.URL
}

func NewGelbooruRequest(apiKey string, userId string, limit int, tags []string) (GelbooruRequest, error) {
	url, urlErr := sourceUrl(apiKey, userId, limit, tags)
	if urlErr != nil {
		return nil, urlErr
	}

	return &gelbooruRequest{url: url}, nil
}

func sourceUrl(apiKey string, userId string, limit int, tags []string) (*url.URL, error) {
	url, urlErr := url.Parse("https://gelbooru.com/index.php")
	if urlErr != nil {
		return nil, urlErr
	}

	q := url.Query()
	q.Set("page", "dapi")
	q.Set("s", "post")
	q.Set("q", "index")
	q.Set("json", "1")
	q.Set("limit", strconv.Itoa(limit))
	joinedTags := strings.Join(tags, " ")
	q.Set("tags", joinedTags)
	if apiKey != "" && userId != "" {
		q.Set("user_id", userId)
		q.Set("api_key", apiKey)
	}
	url.RawQuery = q.Encode()

	return url, nil
}

func (request *gelbooruRequest) execute() (*GelbooruResponse, error) {
	response, httpErr := http.Get(request.url.String())
	if httpErr != nil {
		return nil, httpErr
	}
	if response.StatusCode != http.StatusOK {
		return nil, errors.New("Received " + response.Status + " (" + strconv.Itoa(response.StatusCode) + ") from gelbooru")
	}
	body, readErr := io.ReadAll(response.Body)
	if readErr != nil {
		return nil, readErr
	}

	parsedResponse, parseErr := ParseResponse(body)
	if parseErr != nil {
		return nil, parseErr
	}

	return parsedResponse, nil
}
