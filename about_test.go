package main

import (
	"strings"
	"testing"
)

func TestGenerateAbout(t *testing.T) {
	meta := &videoMetadata{
		Title:       "Test Video",
		Channel:     "TestChannel",
		UploadDate:  "20260115",
		Duration:    "14:32",
		ViewCount:   125000,
		LikeCount:   5400,
		Description: "A test description",
		Chapters: []chapter{
			{Title: "Intro", StartTime: 0},
			{Title: "Main", StartTime: 90},
		},
		Tags: []string{"go", "tui"},
	}

	result := generateAbout(meta, "https://youtube.com/watch?v=123")

	if !strings.Contains(result, "# Test Video") {
		t.Error("missing title heading")
	}
	if !strings.Contains(result, "| Source") {
		t.Error("missing Source field")
	}
	if !strings.Contains(result, "TestChannel") {
		t.Error("missing channel")
	}
	if !strings.Contains(result, "2026-01-15") {
		t.Error("missing formatted date")
	}
	if !strings.Contains(result, "## Chapters") {
		t.Error("missing chapters section")
	}
	if !strings.Contains(result, "00:00") {
		t.Error("missing chapter timestamp")
	}
	if !strings.Contains(result, "## Tags") {
		t.Error("missing tags section")
	}
}

func TestGenerateAbout_noChapters(t *testing.T) {
	meta := &videoMetadata{
		Title:      "No Chapters",
		UploadDate: "20260115",
	}
	result := generateAbout(meta, "https://example.com")
	if strings.Contains(result, "## Chapters") {
		t.Error("should not have chapters section when no chapters")
	}
}
