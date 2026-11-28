package transform

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/bionis-labs/draft/domain"
)

func splitLines(text string) (lines []string, trailingNewline bool) {
	trailingNewline = strings.HasSuffix(text, "\n")
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n"), trailingNewline
}

func joinLines(lines []string, trailingNewline bool) string {
	joined := strings.Join(lines, "\n")
	if trailingNewline {
		joined += "\n"
	}
	return joined
}

func sortLines(text string) string {
	lines, trailing := splitLines(text)
	slices.SortStableFunc(lines, func(a, b string) int {
		return cmp.Or(cmp.Compare(domain.Fold(a), domain.Fold(b)), cmp.Compare(a, b))
	})
	return joinLines(lines, trailing)
}

func dedupeLines(text string) string {
	lines, trailing := splitLines(text)
	seen := map[string]bool{}
	kept := lines[:0]
	for _, line := range lines {
		if seen[line] {
			continue
		}
		seen[line] = true
		kept = append(kept, line)
	}
	return joinLines(kept, trailing)
}

func trimTrailing(text string) string {
	lines, trailing := splitLines(text)
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return joinLines(lines, trailing)
}

func upper(text string) string { return strings.ToUpper(text) }

func lower(text string) string { return strings.ToLower(text) }

func codeFence(text string) string {
	language := ""
	if isJSON(text) {
		language = "json"
	}
	return "```" + language + "\n" + strings.TrimRight(text, "\n") + "\n```\n"
}

func count(text string) string {
	words := len(strings.FieldsFunc(text, unicode.IsSpace))
	characters := len([]rune(text))
	lines := 0
	if text != "" {
		lines = strings.Count(strings.TrimSuffix(text, "\n"), "\n") + 1
	}
	return fmt.Sprintf("%d %s, %d %s, %d %s", words, plural(words, "word"), characters, plural(characters, "character"), lines, plural(lines, "line"))
}

func plural(n int, noun string) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}

func asMarkdown(text string) string {
	title := domain.Body{}
	if parsed, err := domain.ParseBody(text); err == nil {
		title = parsed
	}
	heading := title.Title()
	if heading == "" {
		return text
	}
	rest := strings.TrimLeft(strings.TrimPrefix(strings.TrimLeft(text, " \t\r\n"), firstLine(text)), "\r\n")
	if strings.TrimSpace(rest) == "" {
		return "# " + heading + "\n"
	}
	return "# " + heading + "\n\n" + rest
}

func firstLine(text string) string {
	for line := range strings.Lines(text) {
		if strings.TrimSpace(line) != "" {
			return strings.TrimRight(strings.TrimLeft(line, " \t"), "\r\n")
		}
	}
	return ""
}
