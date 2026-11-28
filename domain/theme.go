package domain

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	themeNameLimit = 40
	themeFontLimit = 200
)

var ThemeColorNames = []string{
	"bg", "panel", "ink", "dim", "head", "accent", "line", "hover", "row", "row-ink", "sel", "sel-ink", "sel-code", "caret", "scroll", "lift",
	"mark", "mark-now",
	"s-kw", "s-str", "s-num", "s-com", "s-fn", "s-type", "s-prop", "s-op", "s-var",
}

var themeColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type ThemeSpec struct {
	ID     string
	Name   string
	Base   string
	Scheme string
	Font   string
	Colors map[string]string
}

type Theme struct {
	look   Look
	name   string
	base   Look
	scheme string
	font   string
	colors map[string]string
}

func NewTheme(spec ThemeSpec) (Theme, error) {
	look, err := ParseLook(spec.ID)
	if err != nil {
		return Theme{}, invalid("theme id", "is not a name of lowercase letters, digits and hyphens")
	}
	if look.IsBuiltIn() {
		return Theme{}, invalid("theme id", "is taken by a built-in look")
	}
	base, err := themeBase(spec.Base)
	if err != nil {
		return Theme{}, err
	}
	name, err := themeName(spec.Name, look)
	if err != nil {
		return Theme{}, err
	}
	scheme := strings.ToLower(strings.TrimSpace(spec.Scheme))
	if scheme != "" && scheme != "dark" && scheme != "light" {
		return Theme{}, invalid("scheme", "is not dark or light")
	}
	font := strings.TrimSpace(spec.Font)
	if utf8.RuneCountInString(font) > themeFontLimit || strings.ContainsAny(font, ";{}<>\n\r") {
		return Theme{}, invalid("font", "is too long or holds a character a font list cannot")
	}
	colors, err := themeColors(spec.Colors)
	if err != nil {
		return Theme{}, err
	}
	return Theme{look: look, name: name, base: base, scheme: scheme, font: font, colors: colors}, nil
}

func themeBase(raw string) (Look, error) {
	if strings.TrimSpace(raw) == "" {
		return Obsidian, nil
	}
	base, err := ParseLook(raw)
	if err != nil || !base.IsBuiltIn() {
		return Look{}, invalid("base", "is not paper, obsidian or cyber")
	}
	return base, nil
}

func themeName(raw string, look Look) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return look.String(), nil
	}
	if utf8.RuneCountInString(name) > themeNameLimit || strings.ContainsFunc(name, func(r rune) bool { return r < ' ' }) {
		return "", invalid("name", "is too long or holds a control character")
	}
	return name, nil
}

func themeColors(raw map[string]string) (map[string]string, error) {
	colors := make(map[string]string, len(raw))
	for name, value := range raw {
		if !slices.Contains(ThemeColorNames, name) {
			return nil, invalid("colors."+name, "is not a color name Draft knows")
		}
		if !themeColor.MatchString(value) {
			return nil, invalid("colors."+name, "is not a #rrggbb color")
		}
		colors[name] = strings.ToLower(value)
	}
	return colors, nil
}

func (t Theme) ID() Look { return t.look }

func (t Theme) Name() string { return t.name }

func (t Theme) Base() Look { return t.base }

func (t Theme) Scheme() string { return t.scheme }

func (t Theme) Font() string { return t.font }

func (t Theme) Colors() map[string]string { return maps.Clone(t.colors) }
