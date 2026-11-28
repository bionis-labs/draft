package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
)

func TestParsePageID(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		ok   bool
	}{
		{"a v7 uuid", "0192f3c4-7a1e-7c3b-9d2e-4a5b6c7d8e9f", true},
		{"surrounding spaces are trimmed", "  abc-1  ", true},
		{"empty", "", false},
		{"upper case", "ABC", false},
		{"a path separator", "a/b", false},
		{"a parent path", "..", false},
		{"too long", strings.Repeat("a", 65), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			id, err := domain.ParsePageID(c.raw)
			if c.ok {
				require.NoError(t, err)
				require.Equal(t, strings.TrimSpace(c.raw), id.String())
				return
			}
			require.ErrorIs(t, err, domain.ErrInvalid)
			require.True(t, id.IsZero())
		})
	}
}

func TestParseBody(t *testing.T) {
	_, err := domain.ParseBody("hola\nhello\n")
	require.NoError(t, err)

	for name, raw := range map[string]string{
		"a NUL byte":     "a\x00b",
		"invalid UTF-8":  "a\xffb",
		"over the limit": strings.Repeat("a", domain.MaxBodyBytes+1),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := domain.ParseBody(raw)
			require.ErrorIs(t, err, domain.ErrInvalid)
		})
	}
}

func TestBody_TitleIsTheFirstNonEmptyLine(t *testing.T) {
	cases := map[string]string{
		"draft, ideas\n- one":     "draft, ideas",
		"\n\n  llamar a Lina  \n": "llamar a Lina",
		"   \n\t\n":               "",
		"":                        "",
	}
	for raw, want := range cases {
		body, err := domain.ParseBody(raw)
		require.NoError(t, err)
		require.Equal(t, want, body.Title())
	}
}

func TestParseLook(t *testing.T) {
	for raw, want := range map[string]domain.Look{"paper": domain.Paper, " Obsidian ": domain.Obsidian, "CYBER": domain.Cyber} {
		got, err := domain.ParseLook(raw)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
	custom, err := domain.ParseLook(" Solar-Dusk ")
	require.NoError(t, err)
	require.Equal(t, "solar-dusk", custom.String())
	require.False(t, custom.IsBuiltIn())
	require.True(t, domain.Cyber.IsBuiltIn())
	for _, raw := range []string{"", "Solar Dusk!", "-dusk", "../etc", strings.Repeat("a", 41)} {
		_, err := domain.ParseLook(raw)
		require.ErrorIs(t, err, domain.ErrInvalid, raw)
	}
}

func TestParseFilePath_RequiresAnAbsolutePath(t *testing.T) {
	path, err := domain.ParseFilePath("/home/user/Development/draft/../draft/app.go")
	require.NoError(t, err)
	require.Equal(t, "/home/user/Development/draft/app.go", path.String())
	require.Equal(t, "app.go", path.Name())

	for _, raw := range []string{"", "app.go", "~/app.go", "../app.go"} {
		_, err := domain.ParseFilePath(raw)
		require.ErrorIs(t, err, domain.ErrInvalid, raw)
	}
}

func TestValidationError_NamesTheFieldAndMatchesErrInvalid(t *testing.T) {
	_, err := domain.ParsePageID("")
	validation, ok := errors.AsType[*domain.ValidationError](err)
	require.True(t, ok)
	require.Equal(t, "page id", validation.Field)
	require.ErrorIs(t, err, domain.ErrInvalid)
}

func mustID(t *testing.T, raw string) domain.PageID {
	t.Helper()
	id, err := domain.ParsePageID(raw)
	require.NoError(t, err)
	return id
}

func mustBody(t *testing.T, raw string) domain.Body {
	t.Helper()
	body, err := domain.ParseBody(raw)
	require.NoError(t, err)
	return body
}

func TestPage_BehaviourReturnsNewValuesAndLeavesTheOriginalAlone(t *testing.T) {
	note := domain.NewNote(mustID(t, "p1"))

	edited := note.Edit(mustBody(t, "hello"))
	pinned := edited.Pin()
	looked := pinned.WithLook(domain.Cyber)

	require.Equal(t, "", note.Body().String())
	require.False(t, edited.IsPinned())
	require.True(t, pinned.IsPinned())
	_, overridden := pinned.LookOverride()
	require.False(t, overridden)

	look, overridden := looked.LookOverride()
	require.True(t, overridden)
	require.Equal(t, domain.Cyber, look)

	_, overridden = looked.WithDefaultLook().LookOverride()
	require.False(t, overridden)
	require.False(t, looked.Unpin().IsPinned())
}

func TestPage_ANotesTitleComesFromItsBodyAndAFilesFromItsName(t *testing.T) {
	note := domain.NewNote(mustID(t, "n1")).Edit(mustBody(t, "\nsync gamma, jueves\n- webhook"))
	require.Equal(t, "sync gamma, jueves", note.Title())
	require.False(t, note.IsFile())

	path, err := domain.ParseFilePath("/home/z/.zshrc")
	require.NoError(t, err)
	file := domain.NewFilePage(mustID(t, "f1"), path, mustBody(t, "# zshrc\nalias ll='ls -lah'"))
	require.Equal(t, ".zshrc", file.Title())
	require.True(t, file.IsFile())
	require.Equal(t, "/home/z/.zshrc", file.File().String())
}

func TestTrashedPage_ExpiresThirtyDaysAfterItWasDestroyed(t *testing.T) {
	destroyed := time.Date(2026, 11, 26, 22, 0, 0, 0, time.UTC)
	trashed := domain.Trash(domain.NewNote(mustID(t, "p1")), destroyed)

	cases := []struct {
		name     string
		now      time.Time
		expired  bool
		daysLeft int
	}{
		{"right after", destroyed, false, 30},
		{"a day later", destroyed.Add(24 * time.Hour), false, 29},
		{"a part of a day counts as a day", destroyed.Add(29*24*time.Hour + time.Hour), false, 1},
		{"on the last instant", destroyed.Add(domain.TrashRetention), true, 0},
		{"long after", destroyed.Add(90 * 24 * time.Hour), true, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.expired, trashed.IsExpired(c.now))
			require.Equal(t, c.daysLeft, trashed.DaysLeft(c.now))
		})
	}
	require.Equal(t, destroyed, trashed.At())
	require.Equal(t, "p1", trashed.Page().ID().String())
}

func TestPinnedFirst_PinnedPagesLeadAndEachGroupKeepsItsOrder(t *testing.T) {
	pages := []domain.Page{
		domain.NewNote(mustID(t, "a")),
		domain.NewNote(mustID(t, "b")).Pin(),
		domain.NewNote(mustID(t, "c")),
		domain.NewNote(mustID(t, "d")).Pin(),
	}

	ordered := domain.PinnedFirst(pages)

	got := make([]string, 0, len(ordered))
	for _, p := range ordered {
		got = append(got, p.ID().String())
	}
	require.Equal(t, []string{"b", "d", "a", "c"}, got)
	require.Equal(t, "a", pages[0].ID().String())
}

func TestParseSyntax(t *testing.T) {
	for raw, want := range map[string]domain.Syntax{"plain": domain.Plain, " Code ": domain.Code} {
		got, err := domain.ParseSyntax(raw)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
	_, err := domain.ParseSyntax("markdown")
	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestPage_ANoteIsPlainUntilSet(t *testing.T) {
	note := domain.NewNote(mustID(t, "n1"))
	require.Equal(t, domain.Plain, note.Syntax())
	require.Equal(t, domain.Code, note.WithSyntax(domain.Code).Syntax())
	_, set := note.SyntaxSetting()
	require.False(t, set)
}

func TestBody_PreviewKeepsTheFirstFourNonEmptyLines(t *testing.T) {
	body := mustBody(t, "\none\n\n  two  \nthree\nfour\nfive\n")

	require.Equal(t, "one\n  two\nthree\nfour", body.Preview())
	require.Empty(t, mustBody(t, "  \n").Preview())
	require.Len(t, []rune(mustBody(t, strings.Repeat("é", 500)).Preview()), 240)
}

func TestFold_LowercasesAndDropsSpanishAccents(t *testing.T) {
	require.Equal(t, "reunion de planificacion nino", domain.Fold("Reunión de PLANIFICACIÓN Niño"))
}

func TestPage_MatchesEveryWordAnywhereIgnoringCaseAndAccents(t *testing.T) {
	page := domain.NewNote(mustID(t, "p1")).Edit(mustBody(t, "Reunión semanal\n- revisar el webhook de pagos"))

	require.True(t, page.Matches(""))
	require.True(t, page.Matches("reunion"))
	require.True(t, page.Matches("WEBHOOK pagos"))
	require.False(t, page.Matches("webhook stripe"))

	path, err := domain.ParseFilePath("/home/z/.zshrc")
	require.NoError(t, err)
	file := domain.NewFilePage(mustID(t, "f1"), path, mustBody(t, "alias ll=ls"))
	require.True(t, file.Matches("zshrc"))
}

func TestPage_ALinkStateIsLinkedUntilTheStoreSaysOtherwise(t *testing.T) {
	id, err := domain.ParsePageID("a")
	require.NoError(t, err)
	page := domain.NewNote(id)

	require.Equal(t, domain.Linked, page.Link())
	require.Equal(t, domain.Gone, page.WithLink(domain.Gone).Link())
	require.Equal(t, "changed", page.WithLink(domain.Changed).Link().String())
	require.Equal(t, "linked", domain.Linked.String())
}

func TestMovedOrder_StaysInsideThePinnedOrUnpinnedGroup(t *testing.T) {
	page := func(raw string) domain.Page {
		id, err := domain.ParsePageID(raw)
		require.NoError(t, err)
		return domain.NewNote(id)
	}
	pages := []domain.Page{page("a"), page("b").Pin(), page("c"), page("d").Pin()}
	idOf := func(raw string) domain.PageID {
		id, err := domain.ParsePageID(raw)
		require.NoError(t, err)
		return id
	}
	names := func(order []domain.PageID) []string {
		out := make([]string, len(order))
		for i, id := range order {
			out[i] = id.String()
		}
		return out
	}

	later, ok := domain.MovedOrder(pages, idOf("b"), 1)
	require.True(t, ok)
	require.Equal(t, []string{"a", "d", "c", "b"}, names(later))

	jumped, ok := domain.MovedOrder([]domain.Page{page("a"), page("b"), page("c"), page("d")}, idOf("a"), 2)
	require.True(t, ok)
	require.Equal(t, []string{"b", "c", "a", "d"}, names(jumped))
	back, ok := domain.MovedOrder([]domain.Page{page("a"), page("b"), page("c"), page("d")}, idOf("d"), -3)
	require.True(t, ok)
	require.Equal(t, []string{"d", "a", "b", "c"}, names(back))
	mixed, ok := domain.MovedOrder([]domain.Page{page("a"), page("b").Pin(), page("c"), page("d").Pin(), page("e")}, idOf("a"), 2)
	require.True(t, ok)
	require.Equal(t, []string{"c", "b", "e", "d", "a"}, names(mixed))

	_, atEdge := domain.MovedOrder(pages, idOf("a"), -1)
	_, unknown := domain.MovedOrder(pages, idOf("zz"), 1)
	_, still := domain.MovedOrder(pages, idOf("a"), 0)
	require.False(t, atEdge)
	require.False(t, unknown)
	require.False(t, still)
}

func TestPageSyntax_AFilePageIsPlainForProseFilesAndCodeForTheRestUnlessTheSettingSaysOtherwise(t *testing.T) {
	id, err := domain.ParsePageID("p")
	require.NoError(t, err)
	body, err := domain.ParseBody("x")
	require.NoError(t, err)
	file := func(path string) domain.Page {
		parsed, err := domain.ParseFilePath(path)
		require.NoError(t, err)
		return domain.NewFilePage(id, parsed, body)
	}

	for _, prose := range []string{"/a/notes.txt", "/a/NOTES.TXT", "/a/readme.md", "/a/run.log"} {
		require.Equal(t, domain.Plain, file(prose).Syntax(), prose)
	}
	for _, code := range []string{"/a/main.go", "/a/Makefile", "/a/data.json"} {
		require.Equal(t, domain.Code, file(code).Syntax(), code)
	}
	require.Equal(t, domain.Code, file("/a/notes.txt").WithSyntax(domain.Code).Syntax())
	require.Equal(t, domain.Plain, file("/a/main.go").WithSyntax(domain.Plain).Syntax())
	require.Equal(t, domain.Plain, domain.NewNote(id).Syntax())
}

func TestParseShortcut_NormalisesTheChordAndRefusesWhatWouldFireWhileTyping(t *testing.T) {
	for raw, want := range map[string]string{
		"Alt+D":                "Alt+D",
		" option + shift + d ": "Alt+Shift+D",
		"shift+cmd+k":          "Cmd+Shift+K",
		"Ctrl+Alt+F12":         "Ctrl+Alt+F12",
		"cmd+space":            "Cmd+Space",
		"Alt+up":               "Alt+Up",
		"Cmd+7":                "Cmd+7",
	} {
		got, err := domain.ParseShortcut(raw)
		require.NoError(t, err, raw)
		require.Equal(t, want, got.String(), raw)
	}
	for _, raw := range []string{"", "D", "Shift+D", "Alt", "Alt+", "Hyper+D", "Alt+F13", "Alt+Tab", "Alt+;", "Alt+DD"} {
		_, err := domain.ParseShortcut(raw)
		require.ErrorIs(t, err, domain.ErrInvalid, raw)
	}
}
