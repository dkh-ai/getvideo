package main

import "fmt"

func generateTranscript(title, url, text string) string {
	return fmt.Sprintf(`# Transcript: %s

**Source:** %s
**Model:** mlx-whisper turbo

---

%s
`, title, url, text)
}
