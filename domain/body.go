package domain

import (
	"strings"
	"unicode/utf8"
)

const MaxBodyBytes = 4 << 20

type Body struct{ text string }

func ParseBody(raw string) (Body, error) {
	if len(raw) > MaxBodyBytes {
		return Body{}, invalid("body", "is larger than 4 MiB")
	}
	if !utf8.ValidString(raw) {
		return Body{}, invalid("body", "is not valid UTF-8")
	}
	if strings.ContainsRune(raw, 0) {
		return Body{}, invalid("body", "contains a NUL byte")
	}
	return Body{text: raw}, nil
}

func (b Body) String() string { return b.text }

const (
	previewLines = 4
	previewRunes = 240
)

func (b Body) Preview() string {
	var lines []string
	for line := range strings.Lines(b.text) {
		if text := strings.TrimRight(line, " \t\r\n"); strings.TrimSpace(text) != "" {
			lines = append(lines, text)
		}
		if len(lines) == previewLines {
			break
		}
	}
	preview := []rune(strings.Join(lines, "\n"))
	if len(preview) > previewRunes {
		preview = preview[:previewRunes]
	}
	return string(preview)
}

func (b Body) Title() string {
	for line := range strings.Lines(b.text) {
		if title := strings.TrimSpace(line); title != "" {
			return title
		}
	}
	return ""
}
