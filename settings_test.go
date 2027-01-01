package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Every WAYSTONE_ setting the program reads or Compose passes must appear in
// docs/deployment.md, and the page must not keep settings that are gone.
func TestDeploymentDocsListEverySetting(t *testing.T) {
	setting := regexp.MustCompile(`WAYSTONE_[A-Z0-9_]+`)
	// Compose-only settings such as WAYSTONE_IMAGE and WAYSTONE_BIND count as
	// settings too, so the page documents them beside the program's own.
	used := map[string]bool{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(d.Name(), ".") || slices.Contains([]string{"web", "site", "e2e"}, d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		// internal/testdb reads WAYSTONE_TEST_DATABASE_URL for tests only.
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasPrefix(filepath.ToSlash(path), "internal/testdb/") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			fun, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := fun.X.(*ast.Ident)
			if !ok || pkg.Name != "os" || (fun.Sel.Name != "Getenv" && fun.Sel.Name != "LookupEnv") {
				return true
			}
			if value, ok := call.Args[0].(*ast.BasicLit); ok {
				if name := strings.Trim(value.Value, `"`); strings.HasPrefix(name, "WAYSTONE_") {
					used[name] = true
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	compose, err := os.ReadFile("compose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range setting.FindAllString(string(compose), -1) {
		used[name] = true
	}
	page, err := os.ReadFile(filepath.Join("docs", "deployment.md"))
	if err != nil {
		t.Fatal(err)
	}
	documented := map[string]bool{}
	for _, name := range setting.FindAllString(string(page), -1) {
		documented[name] = true
	}
	for _, name := range slices.Sorted(maps.Keys(used)) {
		if !documented[name] {
			t.Errorf("docs/deployment.md does not mention %s", name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(documented)) {
		if !used[name] {
			t.Errorf("docs/deployment.md mentions %s, which the program and Compose no longer use", name)
		}
	}
}
