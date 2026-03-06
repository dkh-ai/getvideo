package main

import (
	"fmt"
	"strings"
)

func formatTimestamp(seconds float64) string {
	m := int(seconds) / 60
	s := int(seconds) % 60
	return fmt.Sprintf("%02d:%02d", m, s)
}

func formatCount(n int) string {
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	}
	return fmt.Sprintf("%d", n)
}

func generateAbout(meta *videoMetadata, url string) string {
	var b strings.Builder

	fmt.Fprintf(&b, "# %s\n\n", meta.Title)
	fmt.Fprintln(&b, "| Field    | Value             |")
	fmt.Fprintln(&b, "|----------|-------------------|")
	fmt.Fprintf(&b, "| Source   | %s |\n", url)
	if meta.Channel != "" {
		fmt.Fprintf(&b, "| Channel  | %s |\n", meta.Channel)
	}
	fmt.Fprintf(&b, "| Date     | %s |\n", meta.FormattedDate())
	if meta.Duration != "" {
		fmt.Fprintf(&b, "| Duration | %s |\n", meta.Duration)
	}
	if meta.ViewCount > 0 {
		fmt.Fprintf(&b, "| Views    | %s |\n", formatCount(meta.ViewCount))
	}
	if meta.LikeCount > 0 {
		fmt.Fprintf(&b, "| Likes    | %s |\n", formatCount(meta.LikeCount))
	}

	if meta.Description != "" {
		fmt.Fprintf(&b, "\n## Description\n\n%s\n", meta.Description)
	}

	if len(meta.Chapters) > 0 {
		fmt.Fprint(&b, "\n## Chapters\n\n")
		for _, ch := range meta.Chapters {
			fmt.Fprintf(&b, "- %s -- %s\n", formatTimestamp(ch.StartTime), ch.Title)
		}
	}

	if len(meta.Tags) > 0 {
		fmt.Fprintf(&b, "\n## Tags\n\n%s\n", strings.Join(meta.Tags, ", "))
	}

	return b.String()
}
