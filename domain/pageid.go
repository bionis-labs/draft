package domain

import "strings"

const maxPageIDLength = 64

type PageID struct{ value string }

func ParsePageID(raw string) (PageID, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return PageID{}, invalid("page id", "is empty")
	}
	if len(id) > maxPageIDLength {
		return PageID{}, invalid("page id", "is too long")
	}
	for _, r := range id {
		if !isPageIDRune(r) {
			return PageID{}, invalid("page id", "may only hold lowercase letters, digits and dashes")
		}
	}
	return PageID{value: id}, nil
}

func isPageIDRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-'
}

func (id PageID) String() string { return id.value }

func (id PageID) IsZero() bool { return id.value == "" }
