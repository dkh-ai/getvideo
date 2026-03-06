package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func extractAudio(videoPath, audioPath string) error {
	cmd := exec.Command("ffmpeg", "-i", videoPath, "-vn", "-acodec", "copy", audioPath)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func transcribeAudio(audioPath, outputDir string) error {
	cmd := exec.Command("mlx_whisper", audioPath,
		"--model", "mlx-community/whisper-turbo",
		"--output-dir", outputDir,
		"--output-format", "txt",
	)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func readTranscriptOutput(outputDir string) (string, error) {
	txtPath := filepath.Join(outputDir, "audio.txt")
	data, err := os.ReadFile(txtPath)
	if err != nil {
		return "", fmt.Errorf("read transcript: %w", err)
	}
	return string(data), nil
}
