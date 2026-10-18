package rule34

import "encoding/json"

type Post struct {
	Id           int    `json:"id,omitempty"`            // 19085336
	Score        int    `json:"score,omitempty"`         // 56
	Width        int    `json:"width,omitempty"`         // 1920
	Height       int    `json:"height,omitempty"`        // 1080
	Hash         string `json:"hash,omitempty"`          // 2512e087e94a9ed7ba59e89e8ed07909
	Rating       string `json:"rating,omitempty"`        // explicit
	Source       string `json:"source,omitempty"`        // https://giblycreations.com/
	Change       int    `json:"change,omitempty"`        // 1792340900
	Owner        string `json:"owner,omitempty"`         // gibly
	ParentId     int    `json:"parent_id,omitempty"`     // 0
	Sample       bool   `json:"sample,omitempty"`        // true
	Tags         string `json:"tags,omitempty"`          // 1boy 1girl ...
	HasNotes     bool   `json:"has_notes,omitempty"`     // false
	CommentCount int    `json:"comment_count,omitempty"` // 0
	FileUrl      string `json:"file_url,omitempty"`      // https://api-cdn.rule34.xxx/images/3726/2512e087e94a9ed7ba59e89e8ed07909.jpeg
	PreviewUrl   string `json:"preview_url,omitempty"`   // https://api-cdn.rule34.xxx/thumbnails/3726/thumbnail_2512e087e94a9ed7ba59e89e8ed07909.jpg
	SampleUrl    string `json:"sample_url,omitempty"`    // https://api-cdn.rule34.xxx/samples/3726/sample_2512e087e94a9ed7ba59e89e8ed07909.jpg
	SampleHeight int    `json:"sample_height,omitempty"` // 478
	SampleWidth  int    `json:"sample_width,omitempty"`  // 850
	Status       string `json:"status,omitempty"`        // active
	Image        string `json:"image,omitempty"`         // 2512e087e94a9ed7ba59e89e8ed07909.jpeg
	Directory    int    `json:"directory,omitempty"`     // 3726
}

type Rule34Response struct {
	Posts []Post
}

func ParseResponse(rawRepsonse []byte) (*Rule34Response, error) {
	var posts []Post
	err := json.Unmarshal(rawRepsonse, &posts)
	if err != nil {
		return nil, err
	}

	return &Rule34Response{
		Posts: posts,
	}, nil
}
