package main

import (
	"strings"
	"testing"
)

func TestGenerateTranscript(t *testing.T) {
	result := generateTranscript("Test Video", "https://example.com", "Hello world, this is a test transcript.")
	if !strings.Contains(result, "# Transcript: Test Video") {
		t.Error("missing title")
	}
	if !strings.Contains(result, "**Source:** https://example.com") {
		t.Error("missing source")
	}
	if !strings.Contains(result, "mlx-whisper turbo") {
		t.Error("missing model info")
	}
	if !strings.Contains(result, "Hello world") {
		t.Error("missing transcript text")
	}
}
