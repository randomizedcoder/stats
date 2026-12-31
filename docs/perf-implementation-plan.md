# Implementation plan: algorithmic performance work

Branch: `generics-design` · Status: active plan · Created 2026-12-30

Sources of truth, in precedence order:

1. `docs/design-perf.md` — what each optimisation must do and must
   not change (§5 designs, §7 acceptance targets P1–P7).
2. This document — the order of work, each package's done-when gate,
   and the base-versus-head procedure.
3. `docs/perf-progress.md` — live status against this plan. It is
   updated as each task lands; this plan changes only when scope does.
4. `docs/design-generics.md`, `docs/design-benchmarks.md` — the
   semantics and measurement rules this work inherits.

## 1. Work packages

Dependencies run downward. A work package (P) is done when every task
is checked, `nix flake check` is green, the package's target row in
`design-perf.md` §7.2 has a measured verdict from an idle machine in
`docs/bench/results-perf.md`, and `docs/perf-progress.md` records it.
One optimisation lands as one commit.

| WP | Deliverable | Depends on | Size | Gate |
| --- | --- | --- | --- | --- |
| P0 | Harness: base-versus-head A/B app, the shared random-input helper, suite-2 cells that exercise the deque | — | M | harness reproduces the deque review's 58× from `8915ba4` against `1fb911c` |
| P1 | A2 `Describe`: one sort for every percentile | P0 | S | P1 |
| P2 | A1 `KendallTau` O(n log n) | P0 | L | P2 |
| P3 | A6 type-aware deque crossover; A5 `Range` one pass | P0 | S | P3, P4 |
| P4 | A3 selection for `Median`, `Percentile`, `PercentileNearestRank` | P1 | M | P5 |
| P5 | A4 `MovingMedian` two heaps | P4 | L | P6 |
| P6 | B1 `MovingSum` sliding for integer types | P0 | S | P7 |
| P7 | Upstream proposals for B2–B4 and the root ports; final acceptance run; scoreboard and PR description | P1–P6 | M | `results-perf.md` complete; acceptance tier green on hp5 |

### P0 — harness

- [ ] `nix/apps.nix`: `perf-ab` — takes a base revision and a
      benchmark regex. Materialises the base revision as a detached
      worktree, copies into it every `gen/*_test.go` that differs
      from HEAD (so both sides run the same benchmark file), runs
      both with `BENCH_COUNT=10 -cpu 1 -benchmem` through the
      `environment.txt`, runs `benchstat`, writes the comparison to
      `docs/bench/runs/<date>-perf-<pat>-<host>/`, and refuses to
  call a side clean when its load is above 0.5× the machine's
  thread count. Packaged with `writeShellApplication`. It also
  measures the pair in two code layouts (`BENCH_LAYOUTS`) and
  reports the cells whose ratio moves between them (design-perf §3,
  principle 3; found during P0). benchstat is built by the flake
  (`nix/benchstat.nix`, pinned in `nix/versions.nix`).
- [ ] `gen/oracle_test.go` (test-only): `randomInput[T](seed, n,
      pattern)` for eleven patterns of design-perf §6, PCG-seeded,
      deterministic across machines.
- [ ] `gen/bench2_test.go`: a wide-window cell for the moving
      extrema (w=1000 at n=100,000, float64 and uint32; labelled so
      the existing suites' patterns match it).
- [ ] `gen/moving_extreme_test.go`: the seeded random differential
      from the review committed as a permanent test.
- [ ] Validation: `perf-ab 8915ba4 '^BenchmarkMovingExtrema$'`
      reproduces the review's result within its intervals.

### P1 — A2 `Describe`, one sort

- [ ] `gen/percentile_sorted.go`: `percentileOfSorted(c []float64,
      percent float64) (float64, error)` reproducing root's
      `Percentile` on a sorted array — same validation, same error
      order, same interpolation and `IsInf` branch. Unexported.
- [ ] `gen/describe.go`: `Describe` builds the `float64` image once
      (copying for `float64` input), sorts it, evaluates every
      requested percentile through `percentileOfSorted`, and keeps
      the six scalars and the `err == nil || allowNaN` rule exactly.
      `DescribePercentileFunc` with a caller-supplied function is
      unchanged.
- [ ] Oracle: `percentileOfSorted` against `gen.Percentile[T]` over
      the type matrix (random inputs, percent at 0, 100, invalid,
      NaN; length 1; NaN data); `Describe` new against old for a
      percentile list of length 0, 1, and 9.
- [ ] Permanent benchmark: `BenchmarkGenDescribe` at n=8 and 1M with
      1 and 9 percentiles.
- [ ] Measure P1 on hp5; record in `results-perf.md`; commit
      `perf(gen): describe sorts the data once`.

### P2 — A1 `KendallTau` O(n log n)

- [ ] `gen/kendall.go`: the algorithm of design-perf §5.1 — sort by
      (x, y); merge-count strict inversions and equal pairs over
      the y sequence; finite and infinite run handling; the
      index-order count for infinite runs; `int64` counts; root's
      final arithmetic unchanged.
- [ ] Crossover N₀: below it, delegate to root exactly as today.
      Chosen from a measurement at n ∈ {32, 64, 128, 256, 512}.
- [ ] Oracle against root's `KendallTau` on `float64`: the fixed
      rows of design-perf §5.1 (all-equal x; x sorted with y
      reversed; ±Inf in x, in y, in both; n at N₀−1, N₀, N₀+1) and
      the seeded random differential over all eleven patterns, every
      row bitwise.
- [ ] Permanent benchmark: n ∈ {1,024, 100,000, 1,000,000} on
      random and all-equal-x data.
- [ ] Measure P2 on hp5 (memory at n=1M reported); record; commit
      `perf(gen): count Kendall pairs in O(n log n)`.
- [ ] `docs/design-generics.md` §3.5: note that `KendallTau` is
      native in `gen`, with the integer-count argument.

### P3 — A6 crossover and A5 `Range`

- [ ] Probe build with the deque forced on; measure windows 8–32 for
      every type on hp5 and m5; choose the two constants (float,
      integer) per design-perf §5.6.
- [ ] `gen/moving.go`: `useMovingDeque` takes a float/integer
      predicate; constants cited with the measurement.
- [ ] Crossover table rows at the new constants; the existing
      `moving_extreme_test.go` windows updated to straddle them.
- [ ] `gen/range.go`: single pass; oracle rows for NaN payloads,
      signed zeros, infinities; `BenchmarkGenRange` unchanged (it
      already measures the function).
- [ ] Measure P3 and P4 on hp5; record; two commits:
      `perf(gen): moving-extrema crossover per type` and
      `perf(gen): range in one pass`.

### P4 — A3 selection

- [ ] `gen/select.go`: introselect on a slice range — median-of-three
      (ninther above a size), three-way partition, depth limit
      falling back to `slices.Sort` on the remainder. Unexported,
      generic, no allocation.
- [ ] `Median`, `PercentileNearestRank`: selection on the existing
      copy; even-length `Median` takes the minimum above the
      selected value; `midpoint` unchanged.
- [ ] `Percentile`: `float64` copy of the image, select k, minimum
      above it for `c[k+1]`, then root's formula.
- [ ] Crossover S₀: below it the sort (or, for `Percentile`,
      delegation) stays; chosen from a measurement at n ∈ {8, 16,
      32, 64, 128, 256}.
- [ ] Oracle: every selection function against the sort path and
      (for `Percentile`, `float64`) against root; patterns include
      all-equal, sorted, reversed, heavy ties.
- [ ] Permanent benchmark cells already exist for these families;
      confirm they straddle S₀.
- [ ] Measure P5 on hp5; record; commit
      `perf(gen): select single order statistics instead of sorting`.

### P5 — A4 `MovingMedian` two heaps

- [ ] `gen/heap.go`: a generic binary heap of `{value T; index int}`
      with an explicit less function — two instances form the lower
      (max) and upper (min) halves.
- [ ] `gen/moving.go`: the heap path behind a crossover predicate
      in w and in the number of windows; NaN count per window;
      lazy eviction with a purge-and-rebalance step before every
      top read.
- [ ] Debug invariants (heap sizes differ by at most one; every
      entry index > i − w) asserted in a test-only build path or a
      test helper.
- [ ] Oracle: new path against the sort path, all eleven patterns, w
      straddling the crossover, even and odd w, w=1.
- [ ] Permanent benchmark: `MovingMedian` at w=1000, n=100,000.
- [ ] Measure P6 on hp5; record; commit
      `perf(gen): moving median with paired heaps`.

### P6 — B1 `MovingSum` for integer types

- [ ] `gen/moving.go`: sliding sum behind the integer type predicate
      and a window crossover; float types keep the per-window sum.
- [ ] Oracle: integer types against the per-window sum on random,
      wrapping (near `MaxInt64`/`MinInt64`), and all-equal input;
      float types bitwise unchanged (they take the old path).
- [ ] Measure P7 on hp5; record; commit
      `perf(gen): sliding moving sum for integer types`.

### P7 — upstream proposals and close-out

- [ ] `docs/upstream-perf-proposals.md`: one self-contained section
      each for B2 (pass fusion), B3 (histogram binning), B4 (partial
      shuffle), the root port of the deque, and the root port of
      A1 — each with the `gen` evidence, the exactness argument, and
      a suggested patch shape.
- [ ] Full acceptance tier on hp5 (`nix run .#bench-gen`, all
      suites) against the last acceptance run, to confirm no suite
      regressed from the whole set of changes.
- [ ] `docs/bench/results-perf.md`: the summary table — item, target,
      measured, crossover, costs.
- [ ] `docs/bench/scoreboard.md`: rows P1–P7.
- [ ] `docs/pr-description.md`: a short "algorithmic improvements"
      paragraph with the headline numbers.

## 2. The base-versus-head procedure

`nix run .#perf-ab -- <base-rev> '<bench-regex>'` is the procedure
(P0). It builds both trees with the same test files, runs each side
with `BENCH_COUNT` (10) samples at `BENCH_BENCHTIME` (80ms) on one
CPU, repeats the pair in `BENCH_LAYOUTS` (2) code layouts, writes
`environment.txt`, the raw files and `layout-spread.txt` under
`docs/bench/runs/`, prints the per-cell ratios of every layout and
the `benchstat` table of the first, and exits non-zero if the
machine was not idle. A cell flagged LAYOUT-SENSITIVE is quoted as a
range.

If the harness cannot be used, the manual procedure is the one used
for the deque review and must be followed exactly — in both
layouts, with a padding function added to both trees for the second:

1. On the idle machine, materialise the base revision beside the
   head tree (`git archive <base> | tar -x -C ../stats-base`).
2. Copy into the base tree every `gen/*_test.go` the head adds or
   changes, so both run the same benchmark.
3. Both trees: `go test ./gen -run '^$' -bench '<regex>' -benchmem
   -benchtime 80ms -count=10 -cpu 1`, base then head.
4. Record load before and after; `benchstat base head`; keep the raw
   files under `docs/bench/runs/<date>-perf-<item>-<host>/`.
5. A cell with a benchstat interval of ±5% or more is inconclusive
   and is re-run; a run that started above 0.5× threads is not
   cited.

For iteration before the measured run, the dev tier
(`nix run .#bench-gen-dev`, ~23 min) or a scoped `BENCH_PAT` run on
`bench-gen-pat` is used; its results are never cited.

## 3. Ordering rationale

- **P0 first** because every later package needs the same two things:
  a repeatable A/B measurement and a shared random oracle. Building
  them once, on the one optimisation already landed, also validates
  them.
- **P1 next** as the simplest big win: a contained change, one new
  unexported function, a clean first pass through the whole loop.
- **P2 is the largest win** and the most intricate exactness argument;
  it benefits from the harness and the oracle being proven.
- **P3 is small and closes out the deque review** — guarding a win
  that is already in the tree comes before adding new ones.
- **P4 before P5**: selection is self-contained and its introselect
  is not reused by the heaps, but P4 is the smaller of the two
  data-structure changes and the oracle patterns it adds (sorted,
  reversed, sawtooth) are the ones P5 depends on.
- **P6 anywhere after P0**; it is placed late only because its
  audience (integer moving sums) is the smallest.
- **P7 last**: the proposals quote the final measurements.

## 4. Risks and rollback

- Each optimisation sits behind a crossover predicate with the
  original implementation kept as the reference. Rolling one back is
  reverting one commit; disabling one at run time is raising its
  predicate's constant so the old path always runs.
- A missed target (design-perf §7.2) is a drop, recorded in the
  tracker with the measurement — not a re-tune until it passes.
- An oracle failure is never "fixed" by weakening the oracle. Either
  the new path is wrong, or the design's exactness argument is wrong
  and the item becomes a documented deviation or is dropped.
- The final acceptance run in P7 is the backstop for interactions
  between items (for example P4's selection and P1's single sort).

## 5. Estimates

This plan commits to order and gates, not dates. The one calendar
estimate made on this project so far (a benchmark tier at "15–20
minutes") was wrong by 2.4×, so sizes are given as relative effort
instead: S is a contained change with one new function; M adds a
data structure or a harness; L is a new algorithm with a non-trivial
exactness argument.

## 6. What this plan does not do

- It does not touch root production code, change any signature, or
  add API.
- It does not pursue C1–C3 (rejected at triage in design-perf §4).
- It does not tune loops.
- It does not submit anything upstream; P7 writes the proposals.
