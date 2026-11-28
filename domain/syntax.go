package domain

import "strings"

type Syntax uint8

const (
	Plain Syntax = iota + 1
	Code
)

func ParseSyntax(raw string) (Syntax, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "plain":
		return Plain, nil
	case "code":
		return Code, nil
	}
	return 0, invalid("syntax", "is not plain or code")
}

func (s Syntax) String() string {
	switch s {
	case Plain:
		return "plain"
	case Code:
		return "code"
	}
	return ""
}
