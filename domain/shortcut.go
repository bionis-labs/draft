package domain

import (
	"slices"
	"strconv"
	"strings"
)

type Shortcut struct{ value string }

const (
	DefaultCenterShortcut = "Alt+D"
	DefaultSlabShortcut   = "Alt+Shift+D"
)

var shortcutModifiers = []string{"Cmd", "Ctrl", "Alt", "Shift"}

var shortcutAliases = map[string]string{
	"cmd": "Cmd", "command": "Cmd", "ctrl": "Ctrl", "control": "Ctrl", "alt": "Alt", "option": "Alt", "shift": "Shift",
}

var shortcutNamedKeys = []string{"Space", "Up", "Down", "Left", "Right"}

func ParseShortcut(raw string) (Shortcut, error) {
	parts := strings.Split(strings.TrimSpace(raw), "+")
	key := strings.TrimSpace(parts[len(parts)-1])
	held := map[string]bool{}
	for _, part := range parts[:len(parts)-1] {
		modifier, known := shortcutAliases[strings.ToLower(strings.TrimSpace(part))]
		if !known {
			return Shortcut{}, invalid("shortcut", "holds a modifier that is not Cmd, Ctrl, Alt or Shift")
		}
		held[modifier] = true
	}
	key, ok := shortcutKey(key)
	if !ok {
		return Shortcut{}, invalid("shortcut", "needs a letter, a digit, F1 to F12, Space or an arrow as its key")
	}
	if !held["Cmd"] && !held["Ctrl"] && !held["Alt"] {
		return Shortcut{}, invalid("shortcut", "needs Cmd, Ctrl or Alt as well, or it would fire while you type")
	}
	var chord []string
	for _, modifier := range shortcutModifiers {
		if held[modifier] {
			chord = append(chord, modifier)
		}
	}
	return Shortcut{value: strings.Join(append(chord, key), "+")}, nil
}

func shortcutKey(raw string) (string, bool) {
	upper := strings.ToUpper(raw)
	if len(upper) == 1 && (upper[0] >= 'A' && upper[0] <= 'Z' || upper[0] >= '0' && upper[0] <= '9') {
		return upper, true
	}
	if slices.ContainsFunc(shortcutNamedKeys, func(name string) bool { return strings.EqualFold(name, raw) }) {
		return strings.ToUpper(raw[:1]) + strings.ToLower(raw[1:]), true
	}
	for number := 1; number <= 12; number++ {
		if upper == "F"+strconv.Itoa(number) {
			return upper, true
		}
	}
	return "", false
}

func (s Shortcut) String() string { return s.value }

func (s Shortcut) IsZero() bool { return s.value == "" }
