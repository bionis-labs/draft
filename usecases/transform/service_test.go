package transform_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/transform"
)

type fixedIDs struct{}

func (fixedIDs) NewID() string { return "0192f3c4-7a1e-7c3b-9d2e-4a5b6c7d8e9f" }

func service() *transform.Service {
	return transform.New(fixedIDs{}, func() time.Time { return time.Date(2026, 11, 26, 22, 30, 0, 0, time.UTC) })
}

func run(t *testing.T, id, text string) transform.Result {
	t.Helper()
	result, err := service().Run(t.Context(), transform.RunInput{ID: id, Text: text})
	require.NoError(t, err)
	return result
}

func TestRun_TextAndLineFormats(t *testing.T) {
	cases := []struct {
		name string
		id   string
		in   string
		want string
	}{
		{"format json keeps key order", "format-json", `{"b":1,"a":[1,2]}`, "{\n  \"b\": 1,\n  \"a\": [\n    1,\n    2\n  ]\n}"},
		{"minify json", "minify-json", "{\n  \"a\": 1,\n  \"b\": [ 1, 2 ]\n}\n", `{"a":1,"b":[1,2]}`},
		{"sort ignores case and accents", "sort-lines", "zeta\nÁrbol\nalpha\nbeta\n", "alpha\nÁrbol\nbeta\nzeta\n"},
		{"sort keeps a missing final newline", "sort-lines", "b\na", "a\nb"},
		{"dedupe keeps the first", "dedupe-lines", "a\nb\na\nc\nb\n", "a\nb\nc\n"},
		{"trim trailing spaces and tabs", "trim-trailing", "a  \nb\t\n c \n", "a\nb\n c\n"},
		{"uppercase", "uppercase", "Reunión", "REUNIÓN"},
		{"lowercase", "lowercase", "REUNIÓN", "reunión"},
		{"fence marks json", "code-fence", `{"a":1}`, "```json\n{\"a\":1}\n```\n"},
		{"fence leaves other text unmarked", "code-fence", "hola\n", "```\nhola\n```\n"},
		{"copy as markdown heads with the first line", "copy-markdown", "\nTomar notas\n- uno\n- dos\n", "# Tomar notas\n\n- uno\n- dos\n"},
		{"copy as markdown of one line", "copy-markdown", "solo\n", "# solo\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, run(t, c.id, c.in).Text)
		})
	}
}

func TestRun_ChecklistCyclesPlainUncheckedChecked(t *testing.T) {
	plain := "llamar a Lina"
	unchecked := run(t, "toggle-checklist", plain).Text
	require.Equal(t, "- [ ] llamar a Lina", unchecked)
	checked := run(t, "toggle-checklist", unchecked).Text
	require.Equal(t, "- [x] llamar a Lina", checked)
	require.Equal(t, plain, run(t, "toggle-checklist", checked).Text)

	require.Equal(t, "  * [ ] sub\n\n- [ ] otra\n", run(t, "toggle-checklist", "  * sub\n\notra\n").Text)
}

func TestRun_InsertsTheDateAndAnID(t *testing.T) {
	require.Equal(t, "2026-11-26", run(t, "insert-date", "").Text)
	require.Equal(t, "0192f3c4-7a1e-7c3b-9d2e-4a5b6c7d8e9f", run(t, "insert-id", "").Text)
}

func TestRun_CountReportsWordsCharactersAndLines(t *testing.T) {
	require.Equal(t, "5 words, 26 characters, 2 lines", run(t, "count", "uno dos tres\ncuatro cinco\n").Note)
	require.Equal(t, "0 words, 0 characters, 0 lines", run(t, "count", "").Note)
	require.Equal(t, "1 word, 1 character, 1 line", run(t, "count", "a").Note)
}

func TestRun_InvalidJSONNamesTheLineAndColumn(t *testing.T) {
	_, err := service().Run(t.Context(), transform.RunInput{ID: "format-json", Text: "{\n  \"a\": 1,\n  \"b\": ,\n}"})

	require.ErrorIs(t, err, domain.ErrInvalid)
	validation, ok := errors.AsType[*domain.ValidationError](err)
	require.True(t, ok)
	require.Contains(t, validation.Reason, "line 3")
	_, minify := service().Run(t.Context(), transform.RunInput{ID: "minify-json", Text: "not json"})
	require.ErrorIs(t, minify, domain.ErrInvalid)
}

func TestRun_UnknownFormatIsNotFoundAndBadTextIsInvalid(t *testing.T) {
	_, unknown := service().Run(t.Context(), transform.RunInput{ID: "shred", Text: "x"})
	_, bad := service().Run(t.Context(), transform.RunInput{ID: "uppercase", Text: "a\x00b"})

	require.ErrorIs(t, unknown, domain.ErrNotFound)
	require.ErrorIs(t, bad, domain.ErrInvalid)
}

func TestFormats_EveryOneCanBeRunAndTheCatalogIsACopy(t *testing.T) {
	formats := service().Formats()
	require.NotEmpty(t, formats)
	for _, f := range formats {
		_, err := service().Run(t.Context(), transform.RunInput{ID: f.ID, Text: `{"a": 1}`})
		require.NoError(t, err, f.ID)
	}
	formats[0].Label = "changed"
	require.NotEqual(t, "changed", service().Formats()[0].Label)
}

func TestDetect(t *testing.T) {
	cases := []struct {
		name string
		in   transform.DetectInput
		want string
	}{
		{"a go file by extension", transform.DetectInput{File: "/x/app.go"}, "go"},
		{"zshrc by name", transform.DetectInput{File: "/home/z/.zshrc"}, "shell"},
		{"yaml by extension", transform.DetectInput{File: "/x/deploy.yaml"}, "yaml"},
		{"typescript is javascript", transform.DetectInput{File: "/x/app.ts"}, "javascript"},
		{"the extension wins over the content", transform.DetectInput{File: "/x/a.py", Text: "package main\nfunc main() {}"}, "python"},
		{"json by content", transform.DetectInput{Text: "  {\"id\": \"ord_1\", \"items\": [1, 2]}"}, "json"},
		{"broken json is not json", transform.DetectInput{Text: "{\"id\": "}, "plain"},
		{"go by content", transform.DetectInput{Text: "package main\n\nfunc main() {\n\tx := 1\n}\n"}, "go"},
		{"javascript by content", transform.DetectInput{Text: "const a = require('a')\nconst f = (x) => x + 1\nconsole.log(f(2))"}, "javascript"},
		{"python by content", transform.DetectInput{Text: "import os\n\ndef main():\n    print(1)\n"}, "python"},
		{"shell by content", transform.DetectInput{Text: "export EDITOR=nvim\nalias ll='ls -lah'\ncd $HOME\n"}, "shell"},
		{"shell by shebang", transform.DetectInput{Text: "#!/usr/bin/env bash\nls"}, "shell"},
		{"node by shebang", transform.DetectInput{Text: "#!/usr/bin/env node\nx"}, "javascript"},
		{"yaml by content", transform.DetectInput{Text: "name: draft\nversion: 1\nitems:\n  - id: a\n    kind: note\n"}, "yaml"},
		{"prose stays plain", transform.DetectInput{Text: "Tomar notas\n- anotar y decidir son dos trabajos distintos\n- capturar sin filtro"}, "plain"},
		{"empty is plain", transform.DetectInput{}, "plain"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, transform.Detect(c.in))
		})
	}
}
