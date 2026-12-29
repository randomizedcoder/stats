package gen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestIntegerInstantiationRejected is the Tier 3 compile-time guard
// (implementation-plan WP6): every Float-constrained function must
// refuse Integer instantiation at compile time — the constraint
// doing its job. It writes a tiny throwaway module that imports the
// gen package, builds one snippet per function, and requires each
// build to fail with a constraint error. This costs a second or two
// of `go build` per function and is skipped with -short.

func TestIntegerInstantiationRejected(t *testing.T) {
	if testing.Short() {
		t.Skip("spawns go build per case")
	}

	snippets := map[string]string{
		"Entropy":               "gen.Entropy([]int{1, 2})",
		"Sigmoid":               "gen.Sigmoid([]int{1, 2})",
		"SoftMax":               "gen.SoftMax([]int{1, 2})",
		"Correlation":           "gen.Correlation([]int{1, 2}, []int{1, 2})",
		"Pearson":               "gen.Pearson([]int{1, 2}, []int{1, 2})",
		"Spearman":              "gen.Spearman([]int{1, 2}, []int{1, 2})",
		"KendallTau":            "gen.KendallTau([]int{1, 2}, []int{1, 2})",
		"AutoCorrelation":       "gen.AutoCorrelation([]int{1, 2}, 1)",
		"TTest":                 "gen.TTest([]int{1, 2}, []int{1, 2}, 0)",
		"ZTest":                 "gen.ZTest([]int{1, 2}, []int{1, 2}, 0, 1)",
		"ProbGeom":              "gen.ProbGeom(1, 2, 0)",
		"ExpGeom":               "gen.ExpGeom(0)",
		"VarGeom":               "gen.VarGeom(0)",
		"Round":                 "gen.Round(0, 2)",
		"LinearRegression":      "gen.LinearRegression(gen.Series[int]{{}})",
		"ExponentialRegression": "gen.ExponentialRegression(gen.Series[int]{{}})",
		"LogarithmicRegression": "gen.LogarithmicRegression(gen.Series[int]{{}})",
	}

	// Resolve the repo root (the module that provides gen) from this
	// test file's location; the throwaway module replaces the stats
	// dependency with it.
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	goMod := "module negcompile\n\ngo 1.27\n\nrequire github.com/montanaflynn/stats v0.0.0\n\nreplace github.com/montanaflynn/stats => " + repoRoot + "\n"

	for name, expr := range snippets {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
				t.Fatal(err)
			}
			src := "package main\n\nimport (\n\t\"fmt\"\n\n\t\"github.com/montanaflynn/stats/gen\"\n)\n\nfunc main() {\n\tv, err := " + expr + "\n\tfmt.Println(v, err)\n}\n"
			if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("go", "build", ".")
			cmd.Dir = dir
			// -buildvcs=false isolates the throwaway module from the
			// host: any stray .git above TMPDIR (a broken /tmp/.git, a
			// CI checkout) makes VCS stamping fail before the constraint
			// error is even reached.
			cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod -buildvcs=false", "GOPROXY=off", "GOTOOLCHAIN=local")
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("%s compiled with an Integer instantiation:\n%s", name, out)
			}
			if !strings.Contains(string(out), "does not satisfy") {
				t.Errorf("%s failed to build, but not for the constraint reason:\n%s", name, out)
			}
		})
	}
}
