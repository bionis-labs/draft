package archtest

import (
	"go/ast"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var allowedLayerImports = map[string][]string{
	"domain":   {},
	"usecases": {"domain", "usecases"},
	"config":   {},
	"frontend": {},
	"drivers":  {"domain", "usecases", "drivers"},
	"bridges":  {"domain", "usecases", "drivers", "config", "bridges"},
	"cmd":      {"domain", "usecases", "drivers", "config", "bridges", "frontend", "cmd"},
	"internal": {"domain", "usecases", "drivers", "config", "bridges", "internal"},
}

var purelyStdlibLayers = []string{"domain", "usecases", "config", "frontend"}

var ioPackages = []string{"os", "net", "net/http", "database/sql", "io/ioutil", "os/exec"}

func TestLayers_InnerLayersDoNotImportOuterOnes(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		allowed, known := allowedLayerImports[f.Layer]
		if !known {
			continue
		}
		for _, imp := range f.ImportPath {
			layer, ok := inModule(imp)
			if !ok {
				continue
			}
			require.Truef(t, slices.Contains(allowed, layer), "%s (layer %s) must not import %s", f.Path, f.Layer, imp)
		}
	}
}

func TestLayers_DriversDoNotImportEachOther(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		if f.Layer != "drivers" {
			continue
		}
		own := strings.Join(strings.Split(f.Path, "/")[:2], "/")
		for _, imp := range f.ImportPath {
			rest, ok := strings.CutPrefix(imp, modulePath+"/drivers/")
			if !ok {
				continue
			}
			driver, _, _ := strings.Cut(rest, "/")
			require.Equalf(t, own, "drivers/"+driver, "%s imports another driver %s", f.Path, imp)
		}
	}
}

func TestLayers_ProductionCodeNeverImportsInternalTestSupport(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		if f.Layer == "internal" {
			continue
		}
		for _, imp := range f.ImportPath {
			layer, ok := inModule(imp)
			require.Falsef(t, ok && layer == "internal", "%s imports test support %s", f.Path, imp)
		}
	}
}

func TestLayers_OnlyTheEntryPointImportsTheFrontend(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		if f.Layer == "cmd" {
			continue
		}
		for _, imp := range f.ImportPath {
			layer, ok := inModule(imp)
			require.Falsef(t, ok && layer == "frontend", "%s imports the frontend package", f.Path)
		}
	}
}

func TestPurity_InnerLayersUseOnlyTheStandardLibrary(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		if !slices.Contains(purelyStdlibLayers, f.Layer) {
			continue
		}
		for _, imp := range f.ImportPath {
			if _, ok := inModule(imp); ok {
				continue
			}
			require.Truef(t, isStdlib(imp), "%s imports third-party package %s", f.Path, imp)
		}
	}
}

func TestPurity_DomainAndUsecasesDoNoIO(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		if f.Layer != "domain" && f.Layer != "usecases" {
			continue
		}
		for _, imp := range f.ImportPath {
			require.Falsef(t, slices.Contains(ioPackages, imp), "%s imports %s, I/O belongs in a driver", f.Path, imp)
		}
	}
}

func TestClock_DomainAndUsecasesNeverReadTheClock(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		if f.Layer != "domain" && f.Layer != "usecases" {
			continue
		}
		ast.Inspect(f.File, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "time" && sel.Sel.Name == "Now" {
					t.Errorf("%s reads the clock with time.Now, inject it instead", f.Fset.Position(sel.Pos()))
				}
			}
			return true
		})
	}
}

func TestEnvironment_OnlyTheEdgesReadIt(t *testing.T) {
	banned := map[string]bool{"Getenv": true, "LookupEnv": true, "Environ": true}
	for _, f := range production(loadSources(t)) {
		if f.Layer == "cmd" || f.Layer == "config" {
			continue
		}
		ast.Inspect(f.File, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "os" && banned[sel.Sel.Name] {
					t.Errorf("%s reads the environment, only config and cmd may", f.Fset.Position(sel.Pos()))
				}
			}
			return true
		})
	}
}

func TestTags_PersistenceAndWireTagsLiveOnlyInDrivers(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		if f.Layer != "domain" && f.Layer != "usecases" {
			continue
		}
		ast.Inspect(f.File, func(n ast.Node) bool {
			if field, ok := n.(*ast.Field); ok && field.Tag != nil {
				t.Errorf("%s has a struct tag, tags belong to driver types", f.Fset.Position(field.Pos()))
			}
			return true
		})
	}
}

func TestLayers_OnlyTheDesktopDriverAndTheEntryPointImportWails(t *testing.T) {
	for _, f := range production(loadSources(t)) {
		if f.Layer == "cmd" || strings.HasPrefix(f.Path, "drivers/desktop/") {
			continue
		}
		for _, imp := range f.ImportPath {
			require.Falsef(t, strings.HasPrefix(imp, "github.com/wailsapp/"), "%s imports Wails, only drivers/desktop and cmd may", f.Path)
		}
	}
}
