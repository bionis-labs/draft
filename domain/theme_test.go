package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
)

func TestNewTheme_FillsDefaultsAndNormalisesColors(t *testing.T) {
	theme, err := domain.NewTheme(domain.ThemeSpec{ID: "solar-dusk", Colors: map[string]string{"accent": "#E0A458"}})

	require.NoError(t, err)
	require.Equal(t, "solar-dusk", theme.ID().String())
	require.Equal(t, "solar-dusk", theme.Name())
	require.Equal(t, domain.Obsidian, theme.Base())
	require.Equal(t, map[string]string{"accent": "#e0a458"}, theme.Colors())
}

func TestNewTheme_KeepsNameBaseSchemeAndFont(t *testing.T) {
	theme, err := domain.NewTheme(domain.ThemeSpec{ID: "ink", Name: " Ink ", Base: "Paper", Scheme: "LIGHT", Font: `"Iowan Old Style", serif`})

	require.NoError(t, err)
	require.Equal(t, "Ink", theme.Name())
	require.Equal(t, domain.Paper, theme.Base())
	require.Equal(t, "light", theme.Scheme())
	require.Equal(t, `"Iowan Old Style", serif`, theme.Font())
}

func TestNewTheme_RefusesWhatCouldBreakTheStylesOrTheCycle(t *testing.T) {
	cases := map[string]domain.ThemeSpec{
		"a built-in id":     {ID: "cyber"},
		"a bad id":          {ID: "Solar Dusk"},
		"a custom base":     {ID: "x", Base: "other"},
		"a bad scheme":      {ID: "x", Scheme: "grey"},
		"a long name":       {ID: "x", Name: strings.Repeat("n", 41)},
		"an injecting font": {ID: "x", Font: "serif; background: red"},
		"an unknown color":  {ID: "x", Colors: map[string]string{"sparkle": "#ffffff"}},
		"an alpha color":    {ID: "x", Colors: map[string]string{"bg": "#ffffff80"}},
		"a named color":     {ID: "x", Colors: map[string]string{"bg": "red"}},
	}
	for name, spec := range cases {
		_, err := domain.NewTheme(spec)
		require.ErrorIs(t, err, domain.ErrInvalid, name)
	}
}

func TestTheme_ColorsAreACopy(t *testing.T) {
	theme, err := domain.NewTheme(domain.ThemeSpec{ID: "x", Colors: map[string]string{"bg": "#000000"}})
	require.NoError(t, err)

	theme.Colors()["bg"] = "#ffffff"

	require.Equal(t, "#000000", theme.Colors()["bg"])
}
