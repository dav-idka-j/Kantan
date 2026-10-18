package rule34

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// TODO: Add tests

type Rule34Request interface {
	execute() (*Rule34Response, error)
}

type rule34Request struct {
	url string
}

func NewRule34Request(apiKey string, userId string, limit int, tags []string) Rule34Request {
	return &rule34Request{
		url: sourceUrl(apiKey, userId, limit, tags),
	}
}

func sourceUrl(apiKey string, userId string, limit int, tags []string) string {
	joinedTags := strings.Join(tags, " ") // TODO: Check if the standard library does url encoding for us
	url := "https://api.rule34.xxx/index.php?page=dapi&s=post&q=index&json=1&tags=" + joinedTags + "&limit=" + strconv.Itoa(limit)
	if apiKey != "" && userId != "" {
		url += "&user_id=" + userId + "&api_key=" + apiKey
	}

	return url
}

func (request *rule34Request) execute() (*Rule34Response, error) {
	response, httpErr := http.Get(request.url)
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
