package transform

import "strings"

var bullets = []string{"- ", "* ", "+ "}

func toggleChecklist(text string) string {
	lines, trailing := splitLines(text)
	for i, line := range lines {
		lines[i] = cycleCheck(line)
	}
	return joinLines(lines, trailing)
}

func cycleCheck(line string) string {
	indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
	rest := line[len(indent):]
	if strings.TrimSpace(rest) == "" {
		return line
	}
	switch {
	case strings.HasPrefix(rest, "- [ ] "), strings.HasPrefix(rest, "* [ ] "), strings.HasPrefix(rest, "+ [ ] "):
		return indent + rest[:2] + "[x] " + rest[6:]
	case strings.HasPrefix(rest, "- [x] "), strings.HasPrefix(rest, "* [x] "), strings.HasPrefix(rest, "+ [x] "),
		strings.HasPrefix(rest, "- [X] "), strings.HasPrefix(rest, "* [X] "), strings.HasPrefix(rest, "+ [X] "):
		return indent + rest[6:]
	}
	for _, bullet := range bullets {
		if after, ok := strings.CutPrefix(rest, bullet); ok {
			return indent + bullet + "[ ] " + after
		}
	}
	return indent + "- [ ] " + rest
}
