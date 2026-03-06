package main

import (
	"testing"
)

func TestParseMetadata(t *testing.T) {
	raw := `{
		"title": "Test Video",
		"channel": "TestChannel",
		"upload_date": "20260115",
		"duration_string": "14:32",
		"view_count": 125000,
		"like_count": 5400,
		"description": "A test video description",
		"webpage_url_domain": "youtube.com",
		"chapters": [
			{"title": "Intro", "start_time": 0},
			{"title": "Main", "start_time": 90}
		],
		"tags": ["go", "tui", "terminal"]
	}`

	meta, err := parseMetadata([]byte(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meta.Title != "Test Video" {
		t.Errorf("title = %q, want %q", meta.Title, "Test Video")
	}
	if meta.Channel != "TestChannel" {
		t.Errorf("channel = %q, want %q", meta.Channel, "TestChannel")
	}
	if meta.UploadDate != "20260115" {
		t.Errorf("upload_date = %q, want %q", meta.UploadDate, "20260115")
	}
	if meta.Duration != "14:32" {
		t.Errorf("duration = %q, want %q", meta.Duration, "14:32")
	}
	if meta.Domain != "youtube.com" {
		t.Errorf("domain = %q, want %q", meta.Domain, "youtube.com")
	}
	if len(meta.Chapters) != 2 {
		t.Errorf("chapters count = %d, want 2", len(meta.Chapters))
	}
	if len(meta.Tags) != 3 {
		t.Errorf("tags count = %d, want 3", len(meta.Tags))
	}
}

func TestSanitizeTitle(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"How I Turned Claude Into a Design Tool", "how-i-turned-claude-into-a-design-tool"},
		{"Видео на русском!", "video-na-russkom"},
		{"  Spaces & Special!@#$ Chars  ", "spaces-special-chars"},
		{"A Very Long Title That Should Be Truncated Because It Exceeds The Maximum Length Allowed", "a-very-long-title-that-should-be-truncated-because-it-exceed"},
	}
	for _, tt := range tests {
		got := sanitizeTitle(tt.input)
		if len(got) > 60 {
			t.Errorf("sanitizeTitle(%q) length = %d, want <= 60", tt.input, len(got))
		}
		if got != tt.want {
			t.Errorf("sanitizeTitle(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestBuildFolderName(t *testing.T) {
	meta := &videoMetadata{
		Title:      "How I Turned Claude Into a Design Tool",
		UploadDate: "20260219",
		Domain:     "youtube.com",
	}
	got := buildFolderName(meta)
	want := "20260219-youtube.com-how-i-turned-claude-into-a-design-tool"
	if got != want {
		t.Errorf("buildFolderName = %q, want %q", got, want)
	}
}
