package domain

import (
	"path/filepath"
	"slices"
	"strings"
)

type FilePath struct{ value string }

func ParseFilePath(raw string) (FilePath, error) {
	path := strings.TrimSpace(raw)
	if path == "" {
		return FilePath{}, invalid("file path", "is empty")
	}
	if strings.ContainsRune(path, 0) {
		return FilePath{}, invalid("file path", "contains a NUL byte")
	}
	if !filepath.IsAbs(path) {
		return FilePath{}, invalid("file path", "is not absolute")
	}
	return FilePath{value: filepath.Clean(path)}, nil
}

func (p FilePath) String() string { return p.value }

func (p FilePath) Name() string { return filepath.Base(p.value) }

var proseExtensions = []string{".txt", ".text", ".md", ".markdown", ".log"}

func (p FilePath) IsProse() bool {
	return slices.Contains(proseExtensions, strings.ToLower(filepath.Ext(p.value)))
}

func (p FilePath) IsZero() bool { return p.value == "" }
