package domain

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDomainDoesNotImportInfrastructure(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	dir := filepath.Dir(file)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	forbidden := []string{
		"net/http",
		"database/sql",
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		parsed, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range parsed.Imports {
			value := strings.Trim(imp.Path.Value, `"`)
			// Only standard library paths have no dot in the first element.
			if first, _, _ := strings.Cut(value, "/"); strings.Contains(first, ".") {
				t.Errorf("%s imports %s, which is not in the standard library", entry.Name(), value)
			}
			for _, bad := range forbidden {
				if strings.Contains(value, bad) {
					t.Errorf("%s imports %s", entry.Name(), value)
				}
			}
		}
	}
}
