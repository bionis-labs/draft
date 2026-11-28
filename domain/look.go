package domain

import (
	"regexp"
	"strings"
)

type Look struct{ name string }

var (
	Paper    = Look{name: "paper"}
	Obsidian = Look{name: "obsidian"}
	Cyber    = Look{name: "cyber"}

	InitialLook = Obsidian
)

var lookName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

func ParseLook(raw string) (Look, error) {
	name := strings.ToLower(strings.TrimSpace(raw))
	if !lookName.MatchString(name) {
		return Look{}, invalid("look", "is not a name of lowercase letters, digits and hyphens")
	}
	return Look{name: name}, nil
}

func (l Look) String() string { return l.name }

func (l Look) IsZero() bool { return l == Look{} }

func (l Look) IsBuiltIn() bool { return l == Paper || l == Obsidian || l == Cyber }
