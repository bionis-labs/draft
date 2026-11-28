package archtest

import (
	"go/ast"
	"strings"
	"testing"
)

const maxFunctionLines = 80

func TestStyle_NoCommentsExceptDirectivesAndShortcuts(t *testing.T) {
	for _, f := range loadSources(t) {
		for _, group := range f.File.Comments {
			for _, c := range group.List {
				text := strings.TrimSpace(c.Text)
				if strings.HasPrefix(text, "//go:") || strings.HasPrefix(text, "// shortcut: ") {
					continue
				}
				t.Errorf("%s has a comment, rename or restructure instead: %q", f.Fset.Position(c.Pos()), text)
			}
		}
	}
}

func TestStyle_ShortcutMarkersNameTheLimitAndTheUpgradeTrigger(t *testing.T) {
	for _, f := range loadSources(t) {
		for _, group := range f.File.Comments {
			for _, c := range group.List {
				rest, ok := strings.CutPrefix(c.Text, "// shortcut: ")
				if ok && !strings.Contains(rest, ",") {
					t.Errorf("%s shortcut needs the form 'shortcut: <limit>, <when to upgrade>'", f.Fset.Position(c.Pos()))
				}
			}
		}
	}
}

func TestStyle_NoFunctionPassesTheSizeCap(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		for _, decl := range f.File.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			lines := f.Fset.Position(fn.End()).Line - f.Fset.Position(fn.Pos()).Line + 1
			if lines > maxFunctionLines {
				t.Errorf("%s: %s has %d lines, the cap is %d", f.Path, fn.Name.Name, lines, maxFunctionLines)
			}
		}
	}
}
