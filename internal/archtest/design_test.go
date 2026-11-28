package archtest

import (
	"go/ast"
	"path"
	"slices"
	"strings"
	"testing"
)

const maxConstructorDependencies = 4

var catchAllNames = []string{"util", "utils", "common", "helpers", "base", "shared", "models", "types"}

func TestDesign_NoPackageIsNamedForNothing(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		if slices.Contains(catchAllNames, f.Package) || slices.Contains(catchAllNames, path.Base(path.Dir(f.Path))) {
			t.Errorf("%s: a package named %q says nothing about what it does for the product", f.Path, f.Package)
		}
	}
}

func TestDesign_UsecaseConstructorsTakeAtMostFourDependencies(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		if f.Layer != "usecases" {
			continue
		}
		for _, decl := range f.File.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "New") {
				continue
			}
			if n := parameterCount(fn.Type.Params); n > maxConstructorDependencies {
				t.Errorf("%s: %s takes %d dependencies, the cap is %d, split the capability", f.Path, fn.Name.Name, n, maxConstructorDependencies)
			}
		}
	}
}

func parameterCount(params *ast.FieldList) int {
	count := 0
	for _, field := range params.List {
		count += max(1, len(field.Names))
	}
	return count
}
