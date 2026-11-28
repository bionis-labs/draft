package transform

import (
	"path/filepath"
	"regexp"
	"strings"
)

type DetectInput struct {
	File string
	Text string
}

var byExtension = map[string]string{
	".json": "json", ".go": "go", ".js": "javascript", ".mjs": "javascript", ".cjs": "javascript",
	".ts": "javascript", ".tsx": "javascript", ".jsx": "javascript", ".sh": "shell", ".bash": "shell",
	".zsh": "shell", ".py": "python", ".yaml": "yaml", ".yml": "yaml",
}

var byName = map[string]string{
	".zshrc": "shell", ".bashrc": "shell", ".zprofile": "shell", ".profile": "shell", ".zshenv": "shell",
}

type signal struct {
	pattern *regexp.Regexp
	weight  int
}

var signals = map[string][]signal{
	"go": {
		{regexp.MustCompile(`(?m)^package \w+`), 3},
		{regexp.MustCompile(`(?m)^func (\(\w+ \*?\w+\) )?\w+\(`), 3},
		{regexp.MustCompile(`:= `), 1},
		{regexp.MustCompile(`(?m)^import \(`), 2},
	},
	"javascript": {
		{regexp.MustCompile(`(?m)^(const|let|var) \w+ =`), 2},
		{regexp.MustCompile(`=>`), 1},
		{regexp.MustCompile(`require\(|console\.log|module\.exports`), 2},
		{regexp.MustCompile(`(?m)^import .+ from `), 3},
		{regexp.MustCompile(`(?m)^(async )?function \w+\(`), 2},
	},
	"python": {
		{regexp.MustCompile(`(?m)^def \w+\(.*\):`), 3},
		{regexp.MustCompile(`(?m)^(import \w+|from \w+ import)`), 2},
		{regexp.MustCompile(`(?m)^\s*(elif .+|else):$`), 2},
		{regexp.MustCompile(`\bself\b|\bNone\b|\bTrue\b`), 1},
	},
	"shell": {
		{regexp.MustCompile(`(?m)^(export|alias|source|sudo|cd|echo|set) `), 2},
		{regexp.MustCompile(`(?m)^\$ `), 2},
		{regexp.MustCompile(`\$\{?\w+`), 1},
		{regexp.MustCompile(`(?m)^(fi|done|esac)$`), 2},
		{regexp.MustCompile(`(?m)^if \[`), 2},
	},
	"yaml": {
		{regexp.MustCompile(`(?m)^[\w.-]+:( |$)`), 1},
		{regexp.MustCompile(`(?m)^\s*- [\w.-]+:( |$)`), 2},
		{regexp.MustCompile(`(?m)^---$`), 2},
	},
}

var shebangs = map[string]string{"sh": "shell", "bash": "shell", "zsh": "shell", "python": "python", "python3": "python", "node": "javascript"}

const detectThreshold = 3

func Detect(in DetectInput) string {
	if in.File != "" {
		name := filepath.Base(in.File)
		if language, ok := byName[name]; ok {
			return language
		}
		if language, ok := byExtension[strings.ToLower(filepath.Ext(name))]; ok {
			return language
		}
	}
	return detectByContent(in.Text)
}

func detectByContent(text string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "plain"
	}
	if (strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[")) && isJSON(trimmed) {
		return "json"
	}
	if language, ok := shebangLanguage(trimmed); ok {
		return language
	}
	best, bestScore := "plain", detectThreshold-1
	for _, language := range []string{"go", "javascript", "python", "shell", "yaml"} {
		score := 0
		for _, s := range signals[language] {
			if s.pattern.MatchString(text) {
				score += s.weight
			}
		}
		if score > bestScore {
			best, bestScore = language, score
		}
	}
	return best
}

func shebangLanguage(text string) (string, bool) {
	line, _, _ := strings.Cut(text, "\n")
	rest, ok := strings.CutPrefix(line, "#!")
	if !ok {
		return "", false
	}
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return "", false
	}
	program := filepath.Base(fields[len(fields)-1])
	if filepath.Base(fields[0]) != "env" {
		program = filepath.Base(fields[0])
	}
	language, known := shebangs[program]
	return language, known
}
