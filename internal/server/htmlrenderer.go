package server

// TODO: Add tests
import (
	"html/template"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"davidkaj.de/kantan/internal/common"
)

type Link struct {
	Title string
	Text  string
	Url   string
}

type HtmlRenderer struct {
	baseUrl string
	port    int
	sources []common.FeedSource
}

func NewHtmlRenderer(
	baseUrl string,
	port int,
	sources []common.FeedSource,
) *HtmlRenderer {
	return &HtmlRenderer{
		baseUrl: baseUrl,
		port:    port,
		sources: sources,
	}
}

func (bh *HtmlRenderer) RenderBase(w http.ResponseWriter, r *http.Request) {
	// TODO: Add info on last feed update, last time requested etc.
	// TODO: Split by source
	var page = template.Must(template.New("page").Parse(`
	<!doctype html>
	<html>
  <body>
    <h1>Feeds</h1>
    <ul>
      {{range .}}
        <li><link rel=alternate title="{{.Title}}" type=application/atom+xml href="{{.Url}}">{{.Text}}</a></li>
      {{end}}
    </ul>
  </body>
	</html>
	`))

	links := bh.links()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, links); err != nil {
		http.Error(w, "Could not render page", http.StatusInternalServerError)
	}
}

func (bh *HtmlRenderer) links() []Link {
	sources := bh.sources
	slices.SortFunc(sources, func(a, b common.FeedSource) int {
		return strings.Compare(a.SourceKey(), b.SourceKey())
	})

	var links []Link
	for _, source := range sources {
		sourceKey := source.SourceKey() // TODO: Add this as a title to separate the sources
		feeds := source.GetFeeds()
		slices.SortFunc(feeds, func(a, b common.Feed) int {
			return strings.Compare(a.FeedTitle(), b.FeedTitle())
		})

		for _, feed := range feeds {
			link := Link{
				Title: feed.FeedTitle(),
				Text:  feed.FeedText(),
				Url:   "http://" + bh.baseUrl + ":" + strconv.Itoa(bh.port) + "/atom/" + sourceKey + "/" + feed.FeedSlug(),
			}
			links = append(links, link)
		}
	}

	return links
}
