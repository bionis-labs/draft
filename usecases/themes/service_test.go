package themes_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/themes"
)

type fakeSource struct {
	found    []domain.Theme
	problems []themes.Problem
	err      error
}

func (f fakeSource) List(context.Context) ([]domain.Theme, []themes.Problem, error) {
	return f.found, f.problems, f.err
}

func TestList_ShowsEachThemeWithItsBaseAndColorsAndPassesProblemsThrough(t *testing.T) {
	theme, err := domain.NewTheme(domain.ThemeSpec{ID: "zinc", Name: "Zinc", Base: "cyber", Colors: map[string]string{"bg": "#101010"}})
	require.NoError(t, err)
	service := themes.New(fakeSource{found: []domain.Theme{theme}, problems: []themes.Problem{{File: "x.json", Reason: "bad"}}})

	listing, err := service.List(t.Context())

	require.NoError(t, err)
	require.Equal(t, []themes.ThemeView{{ID: "zinc", Name: "Zinc", Base: "cyber", Colors: map[string]string{"bg": "#101010"}}}, listing.Themes)
	require.Equal(t, []themes.Problem{{File: "x.json", Reason: "bad"}}, listing.Problems)
}

func TestList_NothingFoundIsAnEmptyListNotNull(t *testing.T) {
	listing, err := themes.New(fakeSource{}).List(t.Context())

	require.NoError(t, err)
	require.NotNil(t, listing.Themes)
	require.Empty(t, listing.Themes)
}

func TestList_AReadFailureIsReported(t *testing.T) {
	_, err := themes.New(fakeSource{err: errors.New("disk")}).List(t.Context())

	require.ErrorContains(t, err, "disk")
}
