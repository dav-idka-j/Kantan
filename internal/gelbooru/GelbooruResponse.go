package gelbooru

import "encoding/json"

type Attributes struct {
	Limit  int `json:"limit,omitempty"`
	Offset int `json:"offset,omitempty"`
	Count  int `json:"count,omitempty"`
}

type Post struct {
	Id            int    `json:"id,omitempty"`             // 13135645
	CreatedAt     string `json:"created_at,omitempty"`     // Wed Dec 17 10:08:42 -0600 2025
	Score         int    `json:"score,omitempty"`          // 56
	Width         int    `json:"width,omitempty"`          // 1920
	Height        int    `json:"height,omitempty"`         // 1080
	Md5           string `json:"md5,omitempty"`            // 53eb169261cc6faff64f3e2c888cd9bd
	Rating        string `json:"rating,omitempty"`         // explicit
	Source        string `json:"source,omitempty"`         // CLUB-641
	Change        int    `json:"change,omitempty"`         // 1773613057
	Owner         string `json:"owner,omitempty"`          // achtung
	CreatorId     int    `json:"creator_id,omitempty"`     // 143725
	ParentId      int    `json:"parent_id,omitempty"`      // 0
	Sample        int    `json:"sample,omitempty"`         // 0
	PreviewHeight int    `json:"preview_height,omitempty"` // 196
	PreviewWidth  int    `json:"preview_width,omitempty"`  // 350
	Tags          string `json:"tags,omitempty"`           // 1boy 1girl ...
	Title         string `json:"title,omitempty"`
	HasNotes      string `json:"has_notes,omitempty"`    // false
	HasComments   string `json:"has_comments,omitempty"` // false
	FileUrl       string `json:"file_url,omitempty"`
	PreviewUrl    string `json:"preview_url,omitempty"`
	SampleUrl     string `json:"sample_url,omitempty"`
	SampleHeight  int    `json:"sample_height,omitempty"`
	SampleWidth   int    `json:"sample_width,omitempty"`
	Status        string `json:"status,omitempty"`       // active
	PostLocked    int    `json:"post_locked,omitempty"`  // 0
	HasChildren   string `json:"has_children,omitempty"` // false
}

type GelbooruResponse struct {
	Attributes Attributes `json:"@attributes"`
	Post       []Post     `json:"post,omitempty"`
}

func ParseResponse(rawRepsonse []byte) (*GelbooruResponse, error) {
	var response GelbooruResponse
	err := json.Unmarshal(rawRepsonse, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}
