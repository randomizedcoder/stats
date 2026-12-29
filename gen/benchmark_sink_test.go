package gen_test

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestBenchmarksWriteSink checks that every benchmark in this package
// (internal or external) stores its results in benchmarkSink, directly
// or through a helper. Without the store the compiler can discard the
// work of an inlined call, and the benchmark then times nothing, so a
// slowdown in that function would go unnoticed. Copied from the root
// package's benchmark_sink_test.go so both packages are enforced
// independently.
func TestBenchmarksWriteSink(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	funcs := map[string]*ast.FuncDecl{}
	for _, name := range files {
		// Skip files this Go version or platform doesn't build, which an
		// older parser may not understand
		if ok, err := build.Default.MatchFile(".", name); err != nil {
			t.Fatal(err)
		} else if !ok {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Body != nil {
				funcs[fn.Name.Name] = fn
			}
		}
	}

	// A function writes the sink if it assigns to benchmarkSink or calls a
	// test helper that does. Repeat until no more helpers are found.
	writes := map[string]bool{}
	for changed := true; changed; {
		changed = false
		for name, fn := range funcs {
			if !writes[name] && writesSink(fn.Body, writes) {
				writes[name] = true
				changed = true
			}
		}
	}

	var missing []string
	for name, fn := range funcs {
		if strings.HasPrefix(name, "Benchmark") && !writes[name] {
			missing = append(missing, fmt.Sprintf("%s: %s", fset.Position(fn.Pos()), name))
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Errorf("%s does not store its results in benchmarkSink", m)
	}
}

func writesSink(body *ast.BlockStmt, writers map[string]bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Name == "benchmarkSink" {
					found = true
				}
			}
		case *ast.CallExpr:
			fun := n.Fun
			// Unwrap generic instantiation, e.g. runType[int](...),
			// so a type-parameterized helper counts like any other.
			if idx, ok := fun.(*ast.IndexExpr); ok {
				fun = idx.X
			}
			if list, ok := fun.(*ast.IndexListExpr); ok {
				fun = list.X
			}
			if id, ok := fun.(*ast.Ident); ok && writers[id.Name] {
				found = true
			}
		}
		return !found
	})
	return found
}
