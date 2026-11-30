// Package archtest enforces the layer rules at `go test` time, so a wrong import
// fails CI before it can grow into an import cycle.
//
//	controller → usecase → service → repository → model
//	router     → controller, middleware, common
//	cmd/api    → anything (composition root)
//
// A package may import only the internal packages listed for it, and none of the
// frameworks listed as forbidden. Every package under internal/ must have a rule,
// so adding a package forces a decision about where it sits.
package archtest

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const module = "github.com/bibimoni/travel-planner/workspace/server"

type rule struct {
	allow  []string // internal packages this package may import
	forbid []string // external import-path prefixes this package must not use
}

var (
	gin  = "github.com/gin-gonic/gin"
	gorm = "gorm.io/"
)

var rules = map[string]rule{
	"model":      {allow: nil, forbid: []string{gin, gorm, "github.com/"}},
	"repository": {allow: []string{"model"}, forbid: []string{gin}},
	"service":    {allow: []string{"model", "repository"}, forbid: []string{gin, gorm}},
	"usecase":    {allow: []string{"model", "service"}, forbid: []string{gin, gorm}},
	"common":     {allow: nil, forbid: []string{"github.com/", gorm}},
	"logger":     {allow: nil, forbid: []string{gin, gorm}},
	"response":   {allow: []string{"model", "common", "logger"}, forbid: []string{gorm}},
	"controller": {allow: []string{"model", "usecase", "response", "common"}, forbid: []string{gorm}},
	"middleware": {allow: []string{"model", "response", "common", "logger"}, forbid: []string{gorm}},
	"router":     {allow: []string{"controller", "middleware", "common"}, forbid: []string{gorm}},
	"config":     {allow: nil, forbid: []string{gin, gorm}},
	"database":   {allow: []string{"logger"}, forbid: []string{gin}},
	"archtest":   {allow: nil},
}

func TestLayerImports(t *testing.T) {
	root := filepath.Join("..") // internal/
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pkg := e.Name()
		r, ok := rules[pkg]
		if !ok {
			t.Errorf("internal/%s has no layer rule: add it to rules in archtest", pkg)
			continue
		}
		for _, imp := range importsOf(t, filepath.Join(root, pkg)) {
			if strings.HasPrefix(imp, module+"/internal/") {
				dep := strings.SplitN(strings.TrimPrefix(imp, module+"/internal/"), "/", 2)[0]
				if dep != pkg && !contains(r.allow, dep) {
					t.Errorf("internal/%s must not import internal/%s (allowed: %v)", pkg, dep, r.allow)
				}
				continue
			}
			for _, f := range r.forbid {
				if strings.HasPrefix(imp, f) {
					t.Errorf("internal/%s must not import %s", pkg, imp)
				}
			}
		}
	}
}

// importsOf returns the imports of the non-test .go files in dir (recursively).
func importsOf(t *testing.T, dir string) []string {
	t.Helper()
	seen := map[string]bool{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, s := range f.Imports {
			seen[strings.Trim(s.Path.Value, `"`)] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(seen))
	for imp := range seen {
		out = append(out, imp)
	}
	sort.Strings(out)
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
