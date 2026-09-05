package gelbooru

import (
	"testing"
)

func TestParseResponse(t *testing.T) {
	raw := []byte(`{
		"@attributes": {
			"limit": 100,
			"offset": 0,
			"count": 1
		},
		"post": [
			{
				"id": 13135645,
				"created_at": "Wed Dec 17 10:08:42 -0600 2025",
				"score": 56,
				"width": 1920,
				"height": 1080,
				"md5": "53eb169261cc6faff64f3e2c888cd9bd",
				"rating": "explicit",
				"source": "CLUB-641",
				"change": 1773613057,
				"owner": "achtung",
				"creator_id": 143725,
				"parent_id": 0,
				"sample": 0,
				"preview_height": 196,
				"preview_width": 350,
				"tags": "1boy 1girl",
				"title": "",
				"has_notes": "false",
				"has_comments": "false",
				"file_url": "https://example.com/file.jpg",
				"preview_url": "https://example.com/preview.jpg",
				"sample_url": "https://example.com/sample.jpg",
				"sample_height": 600,
				"sample_width": 1066,
				"status": "active",
				"post_locked": 0,
				"has_children": "false"
			}
		]
	}`)

	got, err := ParseResponse(raw)
	if err != nil {
		t.Fatalf("ParseResponse() returned an error: %v", err)
	}

	if got == nil {
		t.Fatal("ParseResponse() returned nil response")
	}

	if got.Attributes.Limit != 100 {
		t.Errorf("Attributes.Limit = %d; want 100", got.Attributes.Limit)
	}

	if got.Attributes.Offset != 0 {
		t.Errorf("Attributes.Offset = %d; want 0", got.Attributes.Offset)
	}

	if got.Attributes.Count != 1 {
		t.Errorf("Attributes.Count = %d; want 1", got.Attributes.Count)
	}

	if len(got.Post) != 1 {
		t.Fatalf("len(Post) = %d; want 1", len(got.Post))
	}

	post := got.Post[0]

	tests := []struct {
		name string
		got  any
		want any
	}{
		{"ID", post.Id, 13135645},
		{"CreatedAt", post.CreatedAt, "Wed Dec 17 10:08:42 -0600 2025"},
		{"Score", post.Score, 56},
		{"Width", post.Width, 1920},
		{"Height", post.Height, 1080},
		{"MD5", post.Hash, "53eb169261cc6faff64f3e2c888cd9bd"},
		{"Rating", post.Rating, "explicit"},
		{"Source", post.Source, "CLUB-641"},
		{"Owner", post.Owner, "achtung"},
		{"CreatorID", post.CreatorId, 143725},
		{"Tags", post.Tags, "1boy 1girl"},
		{"Status", post.Status, "active"},
		{"HasNotes", post.HasNotes, "false"},
		{"HasComments", post.HasComments, "false"},
		{"FileURL", post.FileUrl, "https://example.com/file.jpg"},
		{"PreviewURL", post.PreviewUrl, "https://example.com/preview.jpg"},
		{"SampleURL", post.SampleUrl, "https://example.com/sample.jpg"},
		{"SampleHeight", post.SampleHeight, 600},
		{"SampleWidth", post.SampleWidth, 1066},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s = %v; want %v", tt.name, tt.got, tt.want)
			}
		})
	}
}

func TestParseResponseInvalidJSON(t *testing.T) {
	raw := []byte(`{"@attributes":`)

	got, err := ParseResponse(raw)
	if err == nil {
		t.Fatal("ParseResponse() error = nil; want an error")
	}

	if got != nil {
		t.Errorf("ParseResponse() response = %#v; want nil", got)
	}
}

func TestParseResponseEmptyJSON(t *testing.T) {
	got, err := ParseResponse([]byte(`{}`))
	if err != nil {
		t.Fatalf("ParseResponse() returned an error: %v", err)
	}

	if got == nil {
		t.Fatal("ParseResponse() returned nil response")
	}

	if got.Attributes != (Attributes{}) {
		t.Errorf("Attributes = %#v; want zero value", got.Attributes)
	}

	if got.Post != nil {
		t.Errorf("Post = %#v; want nil", got.Post)
	}
}
