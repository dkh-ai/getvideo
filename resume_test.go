package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectResumeState(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  phase
	}{
		{
			name:  "complete",
			files: []string{"video.mp4", "about.md", "transcript_source.md"},
			want:  phaseDone,
		},
		{
			name:  "has audio.m4a, no transcript",
			files: []string{"video.mp4", "about.md", "audio.m4a"},
			want:  phaseTranscribing,
		},
		{
			name:  "has video+about, no audio",
			files: []string{"video.mp4", "about.md"},
			want:  phaseAskTranscribe,
		},
		{
			name:  "has video only",
			files: []string{"video.mp4"},
			want:  phaseWritingFiles,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range tt.files {
				os.WriteFile(filepath.Join(dir, f), []byte("test"), 0644)
			}
			got := detectResumeState(dir)
			if got != tt.want {
				t.Errorf("detectResumeState = %d, want %d", got, tt.want)
			}
		})
	}
}
