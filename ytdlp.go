package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

type chapter struct {
	Title     string  `json:"title"`
	StartTime float64 `json:"start_time"`
}

type videoMetadata struct {
	Title       string    `json:"title"`
	Channel     string    `json:"channel"`
	UploadDate  string    `json:"upload_date"`
	Duration    string    `json:"duration_string"`
	ViewCount   int       `json:"view_count"`
	LikeCount   int       `json:"like_count"`
	Description string    `json:"description"`
	Domain      string    `json:"webpage_url_domain"`
	Chapters    []chapter `json:"chapters"`
	Tags        []string  `json:"tags"`
}

func (m *videoMetadata) FormattedDate() string {
	if len(m.UploadDate) != 8 {
		return m.UploadDate
	}
	return m.UploadDate[:4] + "-" + m.UploadDate[4:6] + "-" + m.UploadDate[6:8]
}

func parseMetadata(data []byte) (*videoMetadata, error) {
	var meta videoMetadata
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("parse metadata: %w", err)
	}
	return &meta, nil
}

func fetchMetadata(url string) (*videoMetadata, error) {
	cmd := exec.Command("yt-dlp", "--dump-json", url)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("yt-dlp metadata: %w", err)
	}
	return parseMetadata(out)
}

func sanitizeTitle(title string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	result, _, _ := transform.String(t, title)

	cyrillic := map[rune]string{
		'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "yo",
		'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
		'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
		'ф': "f", 'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "shch",
		'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
	}
	var b strings.Builder
	for _, r := range strings.ToLower(result) {
		if tr, ok := cyrillic[r]; ok {
			b.WriteString(tr)
		} else {
			b.WriteRune(r)
		}
	}
	result = b.String()

	re := regexp.MustCompile(`[^a-z0-9]+`)
	result = re.ReplaceAllString(result, "-")
	result = strings.Trim(result, "-")

	if len(result) > 60 {
		result = result[:60]
		result = strings.TrimRight(result, "-")
	}
	return result
}

func buildFolderName(meta *videoMetadata) string {
	return fmt.Sprintf("%s-%s-%s", meta.UploadDate, meta.Domain, sanitizeTitle(meta.Title))
}
