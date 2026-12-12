package rule34

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TODO: Add tests

type Rule34Request interface {
	execute() (*Rule34Response, error)
}

type Rule34RequestFactory interface {
	NewRequest(apiKey string, userId string, limit int, tags []string) (Rule34Request, error)
}

type rule34RequestFactory struct{}

func (f *rule34RequestFactory) NewRequest(apiKey string, userId string, limit int, tags []string) (Rule34Request, error) {
	return NewRule34Request(apiKey, userId, limit, tags)
}

type rule34Request struct {
	url *url.URL
}

func NewRule34Request(apiKey string, userId string, limit int, tags []string) (Rule34Request, error) {
	url, urlErr := sourceUrl(apiKey, userId, limit, tags)
	if urlErr != nil {
		return nil, urlErr
	}

	return &rule34Request{url: url}, nil
}

func sourceUrl(apiKey string, userId string, limit int, tags []string) (*url.URL, error) {
	url, urlErr := url.Parse("https://api.rule34.xxx/index.php")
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

func (request *rule34Request) execute() (*Rule34Response, error) {
	response, httpErr := http.Get(request.url.String())
	if httpErr != nil {
		return nil, httpErr
	}
	if response.StatusCode != http.StatusOK {
		return nil, errors.New("Received " + response.Status + " (" + strconv.Itoa(response.StatusCode) + ") from Rule34")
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
