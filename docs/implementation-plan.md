# Implementation plan: generics port

Branch: `generics-design` · Status: active plan · Created 2026-12-28

Sources of truth, in precedence order:

1. `docs/design-generics.md` — what the code must do (tiers, constraints,
   semantics, function table §3.5).
2. `docs/design-benchmarks.md` — what the numbers must show (arms,
   hypotheses H1–H7, methodology).
3. This document — the order of work, per-package done-when gates, and
   the dave-m5 arm64 benchmark track.
4. `docs/implementation-progress.md` — live status against this plan.
   Update it as work lands; this plan changes only when scope changes.

## 1. Work packages

Dependencies run strictly downward except where noted. A work package
(WP) is done when every task is checked, `nix flake check` is green on
`l`, the progress doc records it, and — from WP3 on — the phase's
results file exists with both environments' blocks filled (§4).

| WP | Deliverable | Depends on | Size | Gate |
| --- | --- | --- | --- | --- |
| WP0 | Prerequisites: flake, design docs, go.mod 1.27.4 | — | S | done |
| WP1 | `gen` package skeleton: constraints, values, convert | WP0 | S | vet/lint/test green, no public functions yet |
| WP2 | Bench + test infrastructure, nix apps, aarch64-darwin flake, dave-m5 track | WP1 | M | flake check green on both machines |
| WP3 | Tier 1 core: Min, Max, ArgMin, ArgMax, Sum, Mode, Median + tables + parity oracle + suite-1 benchmarks | WP2 | L | H1, H2, H5 verdicts recorded |
| WP4 | Tier 1 remainder + suite-2 benchmarks | WP3 | M | H1/H5 hold for the new families |
| WP5 | Tier 2 delegation wrappers + `Quartiles[T]`/`Outliers[T]`/`Description[T]` + suite 3 | WP3 | M | H3, H4 verdicts recorded |
| WP6 | Tier 3 Float-only set + `Coordinate[T]`/`Series[T]` + suite 4 | WP5 | M | H3 holds for Tier 3 |
| WP7 | Case study, full 12-type matrix report, docs polish, compile-time note | WP4–WP6 | S | results files complete; README/DOCUMENTATION updated |

### WP0 — prerequisites (complete)

- [x] `flake.nix` + `nix/` modular scaffolding (commit `1bd317b`)
- [x] `docs/design-generics.md` (commit `503be13`)
- [x] go.mod `go 1.27.4` + `godebug randautoseed=0` + test fixes
      (commit `0f5d49c`)
- [x] `docs/design-benchmarks.md` (commit `453de9f`)

### WP1 — `gen` skeleton

- [ ] `gen/constraints.go`: `Number`, `Integer`, `Float` as specified
      in design-generics §3.2 (local definitions, no x/exp)
- [ ] `gen/values.go`: `isNaN`, `isPosInf`, `isNegInf` (§3.3, the
      `v != v` and float64-conversion idioms)
- [ ] `gen/convert.go`: `toF64`, `fromF64` (§3.6)
- [ ] `gen/doc.go`: package doc stating the truncation rule, the
      2^53 limit, and the tier model in three paragraphs
- [ ] No exported functions yet; `gen` compiles, vets, lints clean

### WP2 — infrastructure

Benchmarks and tests land with each phase, but their machinery is
built once, here:

- [ ] `gen/benchdata_test.go`: seeded dataset builders — sizes
      {8, 1024, 131072, 1048576} × patterns {random, sorted,
      reversed, all-equal, sawtooth} × type matrix default (§5 of
      design-benchmarks), built at package scope
- [ ] `gen/benchmark_sink_test.go`: `benchmarkSink` + the AST
      sink-checker copied from the root package (design-benchmarks §6)
- [ ] Arm runner helpers so N/G/M/P arms share one dataset per
      sub-benchmark (no per-arm drift)
- [ ] Micro suite (design-benchmarks §7.5): Convert, Sort
      (`slices.Sort` vs `sort.Float64s` vs `slices.Sort[uint32]`),
      Diff (conditional vs naive), IsNaN, Loop (generic vs typed —
      the permanent H6 guard)
- [ ] `TestGenTier1AllocFree` harness (H5) wired to run once per
      function as they land
- [ ] Nix apps: `bench-gen-smoke` (100 ms pass) and `bench-gen`
      (count=10, single-core pinned on Linux, writes
      `docs/bench/runs/<date>-<host>/`), `nix run .#stats-help` updated
- [ ] **Flake systems: add `aarch64-darwin`.** `flake.nix`
      `eachSystem` list gains it; `checks/default.nix` makes `go-race`
      Linux-only (`pkgs.gcc` does not exist on aarch64-darwin; the
      race check stays a Linux concern — darwin gets test, vet,
      gofmt, lint, nix-fmt)
- [ ] **dave-m5 track** (§4 below): sync script (a
      `writeShellApplication` app, `nix run .#sync-m5`), runbook
      section in the progress doc, first `nix flake check` pass on
      dave-m5 recorded
- [ ] `nix flake check` green on `l` (x86_64-linux) and dave-m5
      (aarch64-darwin)

### WP3 — Tier 1 core

The flagship work package: it proves the design or breaks it.

- [ ] Functions in `gen/`, one file each mirroring root layout:
      `Min`, `Max`, `ArgMin`, `ArgMax`, `Sum`, `Mode`, `Median`
      (design-generics §3.7 rules 1–6: exact-in-T, conditional
      difference, `lo + (hi-lo)/2` median, `slices.Sort` with its
      documented NaN-first placement, purity, NaN semantics)
- [ ] Table-driven tests per function per the §5 template:
      `description` + `expected`/`expectedErr` rows, positive /
      negative / boundary / corner classes, run across the 12-type
      matrix via the runner (§5.2), narrow-type rows where range
      matters
- [ ] Parity oracle: `gen.Fn[float64]` vs root bitwise over the
      corpus (testdata, NIST arrays, seeded random, special values)
      + `TestInputsNotMutated[T]` + `TestNoSharedBacking[T]`
- [ ] Suite-1 benchmarks: arms N, G, M (+P for Median) —
      `BenchmarkGen<Fn>` sub-benchmarks over type/size/pattern,
      `BenchmarkManual<Fn>`, `BenchmarkPreconv<Fn>`
- [ ] `docs/bench/results-phase1.md`: both environments (§4),
      hypothesis scoreboard (H1, H2, H5), per design-benchmarks §8
      template — bad news reported as-is
- [ ] If H4-adjacent findings (n/a here) or H1/H2 failures: record
      decision in progress doc before proceeding

### WP4 — Tier 1 remainder

- [ ] `PercentileNearestRank`, `CumulativeSum`, `CumulativeProduct`,
      `CumulativeMin`, `CumulativeMax`, `MovingMin`, `MovingMax`,
      `MovingMedian`, `MovingSum`, `Range`, `Diff`, `Clip`,
      `Winsorize`, `Sample`, `StableSample`, `ChebyshevDistance`,
      `Product`
- [ ] `Sample`/`StableSample` get their own locked RNG source
      (design-generics §2.6/§3.7), never converting values
- [ ] Tables + parity oracle coverage for each; suite-2 benchmarks;
      results-phase2.md
- [ ] Moving-family window boundary rows (window 1, n, n+1)

### WP5 — Tier 2

- [ ] Delegation wrappers for every §3.5 Tier 2 row: means, variance
      and std-deviation families, moments, percentiles, quartile
      family, covariance, correlation-adjacent Tier 2 entries,
      `WeightedMean`, `MedianAbsoluteDeviation`×2, `EWMA`, moving
      average/stddev, `ZScore`, `Rank`, `PercentileOfScore`,
      `Histogram`, `Interp`, `PercentChange`, `Rescale`, distances
      (Euclidean, Manhattan, Minkowski), `Describe`,
      `DescribePercentileFunc`, `QuartileOutliers`
- [ ] Generic structs: `Quartiles[T]`, `Outliers[T]`,
      `Description[T]`
- [ ] Scalar params keep root types (`percent`, `alpha`, `lambda`
      stay `float64`); `Clip` bounds are `T`
- [ ] Tables (truncation rows for Integer instantiations!),
      parity oracle, suite-3 benchmarks, results-phase3.md with the
      H3 verdict and **the H4 quantification** — if H4 exceeds +15%,
      pull the identity fast-path lever (`any(input).([]float64)`,
      design-benchmarks §2) and record the decision
- [ ] 2^53 straddling corpus rows for int64/uint64 in the tables

### WP6 — Tier 3

- [ ] Float-only set: `Entropy`, `Sigmoid`, `SoftMax`,
      `Correlation`/`Pearson`/`Spearman`/`KendallTau`,
      `AutoCorrelation`, `TTest`, `ZTest`, geometric distribution
      trio, `Round`, regression family with `Coordinate[T]`/
      `Series[T]`
- [ ] Compile-time guard test that Integer instantiation is
      rejected (the constraint doing its job)
- [ ] Tables (float types only), parity oracle, suite-4
      benchmarks, results-phase4.md

### WP7 — case study and polish

- [ ] Suite-6 case study (design-benchmarks §7.6): uint32 median
      end-to-end, float32 mean→stdev→zscore pipeline
- [x] One-time full 12-type × suite-1 matrix run for the record (m5 `20261229-0850`, l column pending tonight's run)
- [x] Compile-time cost measurement note: `docs/bench/results-compile.md` (gen adds ~0.12 s to a cold fork build; downstream apps pay nothing measurable; DOCUMENTATION.md left untouched — see the decision there)
- [x] README generics section; DOCUMENTATION regeneration resolved-by-decision (results-compile.md); `gen`
      package examples (Go example tests, mirroring root's
      `examples/`)
- [ ] Upstream-PR checklist: results tables + scoreboard extracted
      into the PR description

## 2. The dave-m5 arm64 benchmark track

Machine facts (recorded in every results file it produces):
Apple Silicon `arm64` (T6050), Darwin 27.3, has Nix with flakes,
reachable as `dave-m5` (dave-m5-eth, 172.16.50.130). It is the
work Mac — shared and MDM-managed — so runs happen when idle and
the environment block records load average.

Why it exists: design-benchmarks §6 already gets two architectures
from CI (`ubuntu-latest` amd64, `ubuntu-24.04-arm`), but CI timing
is noisy and uncontrolled. dave-m5 plus `l` give two *controlled,
same-pinned-toolchain* environments — the same `flake.lock` means
the same Go on both — and Apple Silicon exercises the FMA
fusion-difference called out in `bench.yml` and in the design doc.
Every phase's results file carries both machines' blocks; CI arm64
remains a third, corroborating data point.

Procedure (built as `nix run .#sync-m5` in WP2, shellcheck'd via
`writeShellApplication` per repo policy):

```
rsync -avz --delete \
  --exclude result --exclude 'result-*' \
  --exclude docs/bench/runs \
  ./ dave-m5:~/Downloads/stats/
```

`.git` stays synced (branch parity, clean VCS stamping); `result`
symlinks and previous run artifacts do not. Then on dave-m5:

```
cd ~/Downloads/stats
nix develop -c bash -c 'go test ./gen/ -run '^$' -bench . -benchmem -cpu=1 -count=10'
```

and rsync `docs/bench/runs/` back. Two platform deviations, both
documented in results rather than hidden: darwin has no `taskset`
(core pinning is Linux-only; interleaved rounds absorb drift), and
the `go-race` check does not run there (no `pkgs.gcc` on
aarch64-darwin).

## 3. Ordering rationale

- Infrastructure before functions (WP2 before WP3): the sink checker,
  arm runners and dataset builders are what make suite-1 numbers
  trustworthy; landing them with the first functions instead of
  after means no phase ever ships unmeasured code.
- Tier 1 before Tier 2: Tier 1 carries the load-bearing claims
  (H1, H5) and needs no delegation machinery; its functions also
  stress the constraint set hardest, so failures surface early.
- The aarch64-darwin flake work sits in WP2 so both machines run
  every phase's suite from the first data point onward, not
  retroactively.
- WP7 last: the case study and full matrix are reporting work and
  need all suites present.

## 4. Risks and rollback

| Risk | Mitigation |
| --- | --- |
| H1/H2 fail in WP3 | The design's Tier 1 is ~200 trivial lines; a failure is a code bug, not a design crisis. If the failure is architectural (`slices.Sort` semantics, constraint set), stop, amend design-generics §3.7, record in progress doc |
| H4 exceeds +15% | Pre-registered lever: identity fast path via `any(input).([]float64)` (no element copy; succeeds only when `T` is exactly `float64`) |
| dave-m5 unavailable/idle-window friction | CI arm64 (ubuntu-24.04-arm) is the fallback data point; results files mark machine gaps explicitly rather than leaving blanks |
| Scope creep in root package | The plan never touches root behavior; any root change (beyond what WP0 already did) is out of scope by definition and gets its own discussion |
| Benchmark drift as functions land in later WPs | bench-compare.sh pairs base/head per top-level name; re-run suite-1 when Tier 1 internals change (WP4 touches shared helpers) |

## 5. Estimates

Coarse, in focused sessions: WP1 ½ · WP2 2 · WP3 3 · WP4 2 ·
WP5 2 · WP6 1 · WP7 1. The long pole is WP3's table volume, not the
implementation.

## 6. What this plan does not do

- No changes to root package behavior (WP0's go.mod and test fixes
  were the exception, already landed and reviewed).
- No `Data[T]` method API (open question design-generics §7.3).
- No upstream PR until WP7's checklist explicitly starts it.
- No parallelism/SIMD work regardless of benchmark outcomes
  (design-benchmarks §10).
