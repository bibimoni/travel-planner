// Package archtest enforces the layer rules at `go test` time, so a wrong import
// fails CI before it can grow into an import cycle.
//
//	controller → usecase → service → repository → model
//	router     → controller, middleware, common
//	app        → the service graph and router (shared composition root)
//	cmd/api    → app and process infrastructure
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
	"slices"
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
	"model":           {allow: nil, forbid: []string{gin, gorm, "github.com/"}},
	"repository":      {allow: []string{"model"}, forbid: []string{gin}},
	"service":         {allow: []string{"model", "repository", "logger", "common"}, forbid: []string{gin, gorm}},
	"platform":        {allow: []string{"service", "logger"}, forbid: []string{gin, gorm}},
	"usecase":         {allow: []string{"model", "service", "logger"}, forbid: []string{gin, gorm}},
	"common":          {allow: nil, forbid: []string{"github.com/", gorm}},
	"logger":          {allow: nil, forbid: []string{gin, gorm}},
	"common/response": {allow: []string{"model", "common", "logger"}, forbid: []string{gorm}},
	"controller":      {allow: []string{"model", "usecase", "common", "common/response", "logger"}, forbid: []string{gorm}},
	"middleware":      {allow: []string{"model", "common", "common/response", "logger"}, forbid: []string{gorm}},
	"router":          {allow: []string{"controller", "middleware", "common"}, forbid: []string{gorm}},
	"config":          {allow: nil, forbid: []string{gin, gorm}},
	"database":        {allow: []string{"logger"}, forbid: []string{gin}},
	"app":             {allow: []string{"model", "config", "controller", "database", "middleware", "platform", "repository", "router", "service", "usecase"}},
	"archtest":        {allow: nil},
	"seed":            {allow: []string{"config", "model"}, forbid: []string{gin}},
	"e2e":             {allow: nil},
}

func TestLayerImports(t *testing.T) {
	root := filepath.Join("..") // internal/
	for _, pkg := range packagesUnder(t, root) {
		r, ok := rules[pkg]
		if !ok {
			t.Errorf("internal/%s has no layer rule: add it to rules in archtest", pkg)
			continue
		}
		for _, imp := range importsOf(t, filepath.Join(root, pkg)) {
			if dep, ok := strings.CutPrefix(imp, module+"/internal/"); ok {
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

// packagesUnder returns every directory under root holding Go files, as a slash path relative to root.
func packagesUnder(t *testing.T, root string) []string {
	t.Helper()
	seen := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		rel, err := filepath.Rel(root, filepath.Dir(path))
		seen[filepath.ToSlash(rel)] = true
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(seen))
	for pkg := range seen {
		out = append(out, pkg)
	}
	sort.Strings(out)
	return out
}

// importsOf returns the imports of the non-test .go files directly in dir.
func importsOf(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range f.Imports {
			seen[strings.Trim(s.Path.Value, `"`)] = true
		}
	}
	out := make([]string, 0, len(seen))
	for imp := range seen {
		out = append(out, imp)
	}
	sort.Strings(out)
	return out
}

func contains(list []string, s string) bool {
	return slices.Contains(list, s)
}
