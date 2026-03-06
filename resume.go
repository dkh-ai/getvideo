package main

import (
	"os"
	"path/filepath"
	"strings"
)

func isResumePath(arg string) bool {
	return strings.Contains(arg, "/") || strings.HasPrefix(arg, "resume")
}

func resolveResumePath(arg string) string {
	arg = strings.TrimPrefix(arg, "resume")
	arg = strings.TrimSpace(arg)
	if arg == "" {
		return ""
	}
	if strings.HasPrefix(arg, "~/") {
		home, _ := os.UserHomeDir()
		arg = filepath.Join(home, arg[2:])
	}
	if !strings.Contains(arg, "/") {
		home, _ := os.UserHomeDir()
		arg = filepath.Join(home, "getvideo", arg)
	}
	return arg
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func detectResumeState(dir string) phase {
	hasVideo := fileExists(filepath.Join(dir, "video.mp4"))
	hasAbout := fileExists(filepath.Join(dir, "about.md"))
	hasAudio := fileExists(filepath.Join(dir, "audio.m4a"))
	hasTranscript := fileExists(filepath.Join(dir, "transcript_source.md"))

	switch {
	case hasTranscript:
		return phaseDone
	case hasAudio:
		return phaseTranscribing
	case hasVideo && hasAbout:
		return phaseAskTranscribe
	case hasVideo:
		return phaseWritingFiles
	default:
		return phaseError
	}
}
