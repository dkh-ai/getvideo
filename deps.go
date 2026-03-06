package main

import (
	"fmt"
	"os/exec"
)

type depResult struct {
	name     string
	required bool
	found    bool
	hint     string
}

func checkDep(name string) error {
	_, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("%s not found in PATH", name)
	}
	return nil
}

func checkAllDeps() []depResult {
	deps := []struct {
		name     string
		required bool
		hint     string
	}{
		{"yt-dlp", true, "brew install yt-dlp"},
		{"ffmpeg", true, "brew install ffmpeg"},
		{"mlx_whisper", false, "pip install mlx-whisper"},
	}

	results := make([]depResult, len(deps))
	for i, d := range deps {
		results[i] = depResult{
			name:     d.name,
			required: d.required,
			found:    checkDep(d.name) == nil,
			hint:     d.hint,
		}
	}
	return results
}

func missingRequired() []depResult {
	var missing []depResult
	for _, r := range checkAllDeps() {
		if r.required && !r.found {
			missing = append(missing, r)
		}
	}
	return missing
}
