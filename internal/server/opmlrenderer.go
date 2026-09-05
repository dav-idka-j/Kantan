package server

// TODO: Add tests
import (
	"encoding/xml"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"davidkaj.de/kantan/internal/common"
)

type Outline struct {
	Text    string `xml:"text,attr"`
	Title   string `xml:"title,attr,omitempty"`
	Type    string `xml:"type,attr"`
	XMLURL  string `xml:"xmlUrl,attr"`
	HTMLURL string `xml:"htmlUrl,attr,omitempty"`
}

type OPML struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Head    struct {
		Title string `xml:"title"`
	} `xml:"head"`
	Body struct {
		Outlines []Outline `xml:"outline"`
	} `xml:"body"`
}

type OpmlRenderer struct {
	baseUrl string
	port    int
	sources []common.FeedSource
}

func NewOpmlRenderer(
	baseUrl string,
	port int,
	sources []common.FeedSource,
) *OpmlRenderer {
	return &OpmlRenderer{
		baseUrl: baseUrl,
		port:    port,
		sources: sources,
	}
}

func (bh *OpmlRenderer) RenderOpml(w http.ResponseWriter, r *http.Request) {
	doc := OPML{Version: "2.0"}
	doc.Head.Title = "Kantan feeds"
	doc.Body.Outlines = bh.outlines()

	data, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		http.Error(w, "Could not generate OPML", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="kantanfeeds.opml"`)
	w.Write([]byte(xml.Header))
	_, _ = w.Write(data)
}

func (bh *OpmlRenderer) outlines() []Outline {
	sources := bh.sources
	slices.SortFunc(sources, func(a, b common.FeedSource) int {
		return strings.Compare(a.SourceKey(), b.SourceKey())
	})

	var outlines []Outline
	for _, source := range sources {
		sourceKey := source.SourceKey()
		feeds := source.GetFeeds()
		slices.SortFunc(feeds, func(a, b common.Feed) int {
			return strings.Compare(a.FeedTitle(), b.FeedTitle())
		})

		for _, feed := range feeds {
			outline := Outline{
				Text:    feed.FeedText(),
				Title:   feed.FeedTitle(),
				Type:    "atom",
				XMLURL:  "http://" + bh.baseUrl + ":" + strconv.Itoa(bh.port) + "/atom/" + sourceKey + "/" + feed.FeedSlug(),
				HTMLURL: "http://" + bh.baseUrl + ":" + strconv.Itoa(bh.port) + "/atom/" + sourceKey + "/" + feed.FeedSlug(),
			}
			outlines = append(outlines, outline)
		}
	}

	return outlines
}
