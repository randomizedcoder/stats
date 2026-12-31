# Performance work — progress

Branch: `generics-design` · Plan: `docs/perf-implementation-plan.md` ·
Design: `docs/design-perf.md` · Updated: 2026-12-31 (P0–P2 complete)

How this file is used:

- Every completed task links its evidence (commit, results file, or
  check run). A task without evidence is not done.
- Every work package's completion gets a dated entry in the Decisions
  & deviations section — including the ones that went exactly to
  plan, so an absence of notes is meaningful.
- A target (P1–P7) is marked met only from a base-versus-head
  measurement on an idle machine, recorded in `docs/bench/results-perf.md`.
  Dev-tier or scoped runs never decide a target.
- Machine names: `hp5` = x86_64-linux (Ryzen 5 PRO 2400G, idle — the
  measurement machine); `dave-m5` = aarch64-darwin (Apple M5 Pro);
  `l` = x86_64-linux (Threadripper PRO 3945WX, shared — not used
  for cited numbers).

## Status snapshot

| WP | Deliverable | Status | Commit / evidence |
| --- | --- | --- | --- |
| — | Monotonic-deque moving extrema (landed before this plan) | **Done** — reviewed and verified on idle hp5 | `1fb911c`; `docs/bench/review-moving-extrema.md` |
| P0 | A/B harness, shared random-input helper, suite-2 deque cells | **Done** — validated | `5fd5e6a`, `b3dae6f`; `runs/20261230-1917-perf-BenchmarkMovingExtrema-hp5` |
| P1 | A2 `Describe`: one sort | **Done** — kept; target met on random data, bounded below it on sorted data | `abd0de3`; `runs/20261230-2041-perf-BenchmarkGenDescribe-hp5` |
| P2 | A1 `KendallTau` O(n log n) | **Done** — kept; all four targets met | `18b3297`, `71d915f`; `runs/20261230-2151-…`, `…-2244-…`, `…-2311-…` (hp5) |
| P3 | A6 crossover per type; A5 `Range` one pass | **Done** — kept; crossover target met, `Range` a partial miss for float64 | `24241bd`, `fa8b898`; `runs/20261231-0854-perf-…-hp5`, `runs/20261231-0901-perf-BenchmarkGenRange-hp5` |
| P4 | A3 selection for single order statistics | Not started | — |
| P5 | A4 `MovingMedian` two heaps | Not started | — |
| P6 | B1 `MovingSum` sliding, integer types | Not started | — |
| P7 | Upstream proposals; final acceptance run; scoreboard | Not started | — |

## Target scoreboard

Targets are registered in `docs/design-perf.md` §7.2 before any
measurement. A miss is recorded here as a miss.

| # | Item | Target shape | Accept if | Verdict | Evidence |
| --- | --- | --- | --- | --- | --- |
| P1 | `Describe` | n=1M, 9 percentiles | ≥ 4×; n=8 with 1 percentile ≤ +10% and ≤ +1 alloc | random: **8.4×** float64, 8.3× uint32; sorted: 3.2×, 3.6×; n=8, 1 percentile: −1.9%, 3 → 3 allocations | **Met on random data; partial miss on sorted data**, where the win is bounded at ~3.2× by the fixed scalar passes (`results-perf.md`) |
| P2 | `KendallTau` | n=100,000 | ≥ 50×; all-equal-x ≥ 10×; n ≤ N₀ noise-tied; ≤ 64 MB at n=1M | 131,072: **222×** float64, 215× float32; all-equal x **379×**; n=8 tied; 20 MiB (float64), 36 MiB (float32) at 1M; 915× at 1M (count=1) | **Met**, all four (`results-perf.md`) |
| P3 | moving-extrema crossover | float64, window 16 | ≥ 1.8×; integers at windows 16–31 ≤ +5% | window 16: **1.92× / 1.88×** (two layouts); window 12: −25% / −21%; integers: 16–23 same code, 24–31 deque (−11.5% / −12.2% at 24, both layouts) | **Met**; the integer gain at 24 is below the run's 17-point noise floor and is supported by the same-binary probe and dave-m5 (`results-perf.md`) |
| P4 | `Range` (landed in WP3) | n=1024, 1M | ≥ 35%; n=8 ≤ +10% | uint32, int64: −40% to −46% at both sizes; float64: **−29%** at 1,024, −36% / −35% at 1M; n=8: −37% to −40% | **Partial miss:** met by the integer types and at n=8; float64 misses at 1,024 and is on the line at 1M. The float loop keeps its NaN test and both comparisons, so it saves less than the integer loop, whose NaN test is dead code (`results-perf.md`) |
| P5 | selection | `Median`, n=1M | ≥ 2×; n=8…64 ≤ +10%; all-equal at 1M ≥ 2× | — | — |
| P6 | `MovingMedian` | w=1000, n=100,000 | ≥ 10×; w=4 ≤ +10%; ≤ 3 allocs | — | — |
| P7 | `MovingSum` (integers) | w=1000, n=100,000 | ≥ 20×; floats noise-tied | — | — |

## Work package detail

Each list mirrors the plan. A box is checked here when the task is
committed, with its evidence in the Decisions & deviations log.

### Before this plan — the deque (`1fb911c`)

- [x] Monotonic-deque `MovingMin`/`MovingMax`, crossover
      `window >= 32 && windows >= 64`, stack storage to window 64
- [x] Fixed-vector differential tests at every crossover constant,
      with signed zeros, NaN payloads, ring wrap, sorted and
      reversed input, a named type
- [x] Ad-hoc benchmark `BenchmarkMovingExtrema` and a results
      section (measured on a loaded `l`; superseded below for
      citation by the idle hp5 run)

Verified for this plan (`docs/bench/review-moving-extrema.md`):
on hp5, base `8915ba4` against head `1fb911c`, n=100,000 random —
58× / 56× at window 1000 (float64 / uint32), 3.1× at window 32,
tied at 16; one extra allocation above window 64; all-NaN input
3.0× slower. A seeded random oracle of 1,800 cases over seven
patterns is bitwise equal to the scalar reference and to root for
non-NaN values.

### P0 — harness

- [x] `perf-ab` app in `nix/apps.nix` — base tree from `git archive`
      plus the head's test files; head tree from HEAD plus the
      working tree's `gen/`; two code layouts; load guard; benchstat
      built by the flake (`nix/benchstat.nix`) with a flake check on
      its output format (`5fd5e6a`, `b3dae6f`)
- [x] `gen/oracle_test.go`: `randomInput[T]` over the eleven
      patterns of design-perf §6, with integer stand-ins for the
      special float values (`5fd5e6a`)
- [x] Suite-2 wide-window cells for the three moving families
      (window 1000; 131,072 elements for min, max, sum; 16,384 for
      the median, whose per-window sort makes the full length cost
      6.8 s and 1 GB per op) (`5fd5e6a`)
- [x] `TestMovingExtremaRandom`: 22,000 seeded trials over every
      pattern on float64, float32, int64, uint32 and a named uint64,
      windows on both sides of both crossover constants; on its own
      it covers 100% of the deque path; root parity on NaN-free
      float64 (`5fd5e6a`)
- [x] Validation: `perf-ab 8915ba4` reproduces the review's base
      figures to the digit and its head figures within the layout
      range below (`runs/20261230-1917-perf-BenchmarkMovingExtrema-hp5`)

### P1 — A2 `Describe`

- [x] `percentileOfSorted` in `gen/percentile_sorted.go`, with
      `sortedPercentileImage`: root's own sort (`sort.Float64s`) on the
      image, so the two signed zeros land in the same order (`abd0de3`)
- [x] `Describe` single-sort path; the image is the conversion itself
      for every type but `[]float64`, sorted in place; entries fit one
      slice; `DescribePercentileFunc` unchanged in behaviour
      (`abd0de3`)
- [x] Oracle (`gen/describe_oracle_test.go`): the per-percentile
      implementation kept as the reference; 17 fixed rows; random input
      from all eleven patterns over six types and seven percentile
      lists (including invalid and NaN percents), lengths 0 to 300;
      root parity for float64; input purity. Passing on amd64 and arm64
- [x] Structure pinned: `TestDescribeAllocationsFollowOneSort` — nine
      percentiles add at most two allocations over none (14–23 on the
      old path)
- [x] `BenchmarkGenDescribe`: every size, random and sorted, one and
      nine percentiles, three arms
- [x] Measured on hp5 (`runs/20261230-2041-perf-BenchmarkGenDescribe-hp5`),
      recorded in `results-perf.md`, committed `perf(gen): describe
      sorts the data once` (`abd0de3`)

### P2 — A1 `KendallTau`

- [x] Count with run handling in `gen/kendall.go`: order by x, a
      Fenwick tree over y ranks, a run added only after all its
      elements have asked; concordant pairs by subtraction
      (`18b3297`)
- [x] Crossover N₀ = 256, from `BenchmarkKendallCrossover` on idle
      hp5 (`runs/20261230-2110-hp5-kendall-crossover/`): at 256 the
      count is faster on every pattern (23–82%); at 128 it is 26%
      slower on the loop's best case
- [x] Oracle (`gen/kendall_oracle_test.go`): root's own function as
      the reference, 33 fixed cases read both ways (ties, equal
      infinities in x alone, in y alone, in both, mixed signs), every
      pairing of the eleven patterns at every length to 300 and 1,000
      to 4,096 on a subset, plus the public function on both sides of
      the crossover; amd64 and arm64
- [x] Permanent cells: `BenchmarkGenKendallTauPairs` — two variables
      that are not the same (shuffled, reversed, small alphabet,
      all-equal x), 1,024 by default and the larger sizes with
      `BENCH_KENDALL_FULL=1` (`18b3297`, `71d915f`)
- [x] Measured on hp5 in three clean runs, memory at n=1M reported,
      recorded in `results-perf.md`, committed `perf(gen): count
      KendallTau's pairs in O(n log n)`
- [x] `design-generics.md` §3.5 note

### P3 — A6 crossover, A5 `Range`

- [x] Kernel probe `BenchmarkMovingCrossover` (scan against deque
      in one binary, eight types, windows 8–32, n=100,000, count=10)
      on idle hp5 and dave-m5 (opportunistic, load disclosed);
      constants chosen by the design's rule: **floats 12,
      integers 24** (`runs/20261231-0010-{hp5,dave-m5}-moving-crossover/`)
- [x] `useMovingDeque[T]` per type class, two integer comparisons
      as before; fixed and random oracle sweeps straddle both
      constants; `TestUseMovingDeque` pins the switch
- [x] Permanent cells: `BenchmarkGenMovingMin` at windows 12, 16 and
      24 over 131,072 elements
- [x] Measured on hp5 (`runs/20261231-0854-perf-…-hp5/`): window 16
      1.92× / 1.88×; committed `perf(gen): moving-extrema crossover
      per type`
- [x] `Range` in one pass with an oracle that keeps the two-pass
      function as its reference (fixed rows and random input, bitwise;
      run against the old code first)
- [x] Measured on hp5 (`runs/20261231-0901-perf-BenchmarkGenRange-hp5/`):
      integer types −40% to −46%, float64 −29% to −40%; committed
      `perf(gen): range in one pass`; the float64 target at 1,024
      is a partial miss, recorded
- [x] P3 recorded; two commits. (P4 is measured when it lands.)

### P4 — A3 selection

- [ ] `gen/select.go` introselect
- [ ] `Median`, `PercentileNearestRank`, `Percentile` on selection
- [ ] Crossover S₀ measured and set
- [ ] Oracle against the sort path and root
- [ ] P5 measured on hp5; recorded; committed

### P5 — A4 `MovingMedian`

- [ ] Generic heap of `{value, index}`
- [ ] Heap path behind a crossover; NaN count; lazy eviction
- [ ] Invariant checks in tests
- [ ] Oracle over all eleven patterns, even and odd w
- [ ] P6 measured on hp5; recorded; committed

### P6 — B1 `MovingSum`

- [ ] Sliding path for integer types behind a crossover
- [ ] Oracle incl. wrapping input
- [ ] P7 measured on hp5; recorded; committed

### P7 — upstream proposals and close-out

- [ ] `docs/upstream-perf-proposals.md` — includes the root port of P1
      (`Describe` sorting once for all its percentiles; the formula is
      already root's)
- [ ] Full acceptance tier on hp5 against the last acceptance run
- [ ] `results-perf.md` summary table
- [ ] Scoreboard rows P1–P7
- [ ] PR description paragraph

## Decisions & deviations log

| date | item | decision |
| --- | --- | --- |
| 2026-12-31 | A6 | **Crossover at window 12 for floats and 24 for integers**, the lowest windows where the deque wins by ≥ 10% on both machines for every type in the class. The 64-bit integers decide the integer constant (int64 gains only 4% at 20 on hp5); the narrower integers would tolerate 20, but the design fixes one constant per class. `windows >= 64` kept. |
| 2026-12-31 | A6 | **The deque is not alone in being placement-sensitive.** In the P3 A/B the integer scan cells, whose code is identical on both sides, moved up to 17 points between layouts while their base figures held to three digits. So cross-binary differences under about 17 points on hp5 are inconclusive (`load-audit.md`, rule 5), and P0's open question is closed: no attempt to make the deque placement-insensitive, since the unchanged scan behaves the same way. |
| 2026-12-31 | A5 | **`Range`'s float64 target is a partial miss.** One pass saves 40–46% for integer types but 29% at 1,024 and about 35% at 1M for float64, whose loop keeps its NaN test and both comparisons. No loop micro-tuning to close the gap: the remaining step (skipping the second comparison when the first succeeds) fires rarely and is excluded by design. |
| 2026-12-30 | scope | **Exactness over speed.** Only changes that keep every returned value bit-identical are in scope; floating-point re-association is excluded outright, which rejects sliding float windows and one-pass variance (`design-perf.md` §4, C1–C3). |
| 2026-12-30 | A2 | **`Describe` takes only the sorts.** A fused single pass for its six scalars was considered and dropped: root's `Mean` and deviation functions carry overflow hardening (a rescaling branch, a scaled variance) that a native rewrite would have to reproduce. The repeated sorts are the win; the scalars stay with the functions that compute them today. |
| 2026-12-30 | A1 | **`KendallTau` becomes native in `gen`** — the one delegated function this work implements natively, because an asymptotic win cannot be had through delegation. Correctness rests on the integer-count argument (identical counts give an identical `float64`) and the oracle. |
| 2026-12-30 | A1 | **Root's infinity quirk in `KendallTau` is mirrored, not fixed.** Two equal infinities are not a tie under root's subtraction rule. A rewrite that "corrected" this would return a different number; it is pinned by an oracle pattern instead. |
| 2026-12-30 | B2–B4 | **Upstream proposals only.** Pass fusion, histogram binning, and a partial shuffle live in root functions that `gen` delegates to; implementing them natively would turn delegated functions into hand-written numerics for a constant-factor gain. |
| 2026-12-30 | review | **The deque's crossover is conservative.** Measured on hp5: the deque wins from window 12–16 for `float64` and from 16–32 for `uint32`; the predicate `window >= 32` leaves 2–2.5× on the table for floats at windows 16–31. Tracked as P3. |
| 2026-12-30 | review | **The deque path is unguarded by the suites** (suite 2 uses window 4). A wide-window cell and the random oracle are P0 tasks. |
| 2026-12-30 | P2 | **The count mirrors two index-order rules of the root package that the design did not list.** A pair with equal infinities in y and differing x is discordant when x is larger at the earlier index: `dy` is NaN and does not change sign when the pair is read the other way, so the classification depends on index order. A comparison-based rewrite would naturally count it differently. Fixed cases force it; the design's §5.1 rule is mirrored, not corrected. |
| 2026-12-30 | P2 | **The crossover is the smallest size at which nothing is lost, not the point of equality.** Equality on the loop's best case lies near 190; at 256 the count wins on every pattern, so `kendallCrossoverN` is 256. |
| 2026-12-30 | P0 | **`perf-ab` keeps marked test files off the base side.** A test file naming things only the head has (the kernel timed below its crossover, and the oracle that reaches it) cannot compile on the base revision; a line `// perf-ab: head-only` keeps it out of the copy. The marker sits on the smallest file it can, so the two binaries stay as alike as possible (`fe21132`). |
| 2026-12-30 | P1 | **The target is met on random data and missed on sorted data, and both are recorded.** The P1 target (n=1M, 9 percentiles, ≥ 4×) named no data pattern. Random data gives 8.4×; already-sorted data gives 3.2×, because `sort.Float64s` is ten times cheaper on sorted input, so the eight removed sorts were small and the five fixed summary passes dominate. No one-sort design exceeds ~3.2× there. Treated as a partial miss, not redefined as a pass. |
| 2026-12-30 | P1 | **The reference is the per-percentile implementation, kept in the test file.** `Describe` and `DescribePercentileFunc` share `describeScalars`; `gen.Percentile[T]` still delegates per call, so the oracle's ground truth is independent of the new path. |
| 2026-12-30 | P0 | **The deque kernel is placement-sensitive, and so is the scan.** Unchanged `gen` code runs at 1.7 ms or 2.7 ms at window 1000 depending only on which test files are linked into the binary (code alignment on Zen 1; ruled out: compiler version, load, heap and data layout). The harness therefore measures every pair in two code layouts and flags cells whose ratio moves by more than ten points. The deque's wide-window win is quoted as a range: 37–69× for float64, 37× for uint32 (`review-moving-extrema.md`, "Code layout"). |
| 2026-12-30 | P0 | **The head side may be uncommitted, and is labelled.** A prototype is measured before it is decided, so `perf-ab` measures the working tree's `gen/` and records whether it was a committed tree. |
| 2026-12-30 | P0 | **The load threshold uses the machine's thread count.** hp5's sessions see 2 of its 8 CPUs; a two-CPU threshold would be filled by the benchmark's own single thread. `load-audit.md` rule 3 now says so; rule 4 records the layout rule. |
| 2026-12-30 | review | **The deque's citable numbers are the idle run's.** The commit's results table came from `l` at load 39–41 (82×/71×/59×/37×); under the load rule the hp5 figures (58×/56×/37×/55×) are cited, or both with the load disclosed. |

## Run log

| when | what | machine · load | artifact |
| --- | --- | --- | --- |
| 2026-12-30 16:22 | moving extrema, base vs head, n=100,000 (loaded; indicative only) | `l` · load 39.24–41.41 | `runs/20261230-1622-l-moving-deque/` |
| 2026-12-30 ~17:00 | moving extrema, base `8915ba4` vs head `1fb911c`, count=10, plus crossover map at windows 4–64 and window-count crossover | `hp5` · load 0.00 | `docs/bench/review-moving-extrema.md` |
| 2026-12-30 18:47 | `perf-ab` validation, first attempt: started at load 3.44 (own sync and build just before) | `hp5` · 3.44 / 3.49 / 1.52 → **not citable** | deleted; superseded by 19:17 |
| 2026-12-30 19:17 | `perf-ab 8915ba4` validation, `^BenchmarkMovingExtrema$`, count=10, 80 ms, two layouts, go 1.27.5 | `hp5` · 0.05 / 0.31 / 0.45 at start, clean throughout | `runs/20261230-1917-perf-BenchmarkMovingExtrema-hp5/` |
| 2026-12-30 20:41 | P1: `perf-ab 7b6b8a0`, `^BenchmarkGenDescribe$`, count=10, 80 ms, two layouts, go 1.27.5 | `hp5` · 0.08 at start, peak 1.02, clean throughout | `runs/20261230-2041-perf-BenchmarkGenDescribe-hp5/` |
| 2026-12-30 21:10 | P2: `BenchmarkKendallCrossover`, the two kernels in one binary, count=10, 300 ms, `-cpu 1` | `hp5` · 0.00 before and after | `runs/20261230-2110-hp5-kendall-crossover/` |
| 2026-12-30 21:38 | P2 first attempt: the base side did not compile (a head-only test file was copied across) | `hp5` · 0.00 | deleted; superseded by 21:51 and the head-only marker |
| 2026-12-30 21:51 | P2: `perf-ab f50afb1`, `^BenchmarkGenKendallTau(Pairs)?$`, count=10, 80 ms, two layouts | `hp5` · 0.00 at start, clean throughout | `runs/20261230-2151-perf-BenchmarkGenKendallTauPairs-hp5/` |
| 2026-12-30 22:44 | P2: all-equal x at 131,072, `BENCH_KENDALL_FULL=1`, count=10, two layouts | `hp5` · 0.00 at start, clean throughout | `runs/20261230-2244-perf-…-allequalx-hp5/` |
| 2026-12-30 23:11 | P2: n=1,048,576, `BENCH_KENDALL_FULL=1 BENCH_COUNT=1 BENCH_LAYOUTS=1` (one base iteration is 17 min per arm) | `hp5` · 0.00 at start, clean throughout | `runs/20261230-2311-perf-…-1048576-hp5/` |
| 2026-12-31 00:10 | P3: `BenchmarkMovingCrossover`, scan against deque in one binary, eight types, windows 8–32, count=10, 300 ms | `hp5` · 0.00 before, 1.00 during (own thread) | `runs/20261231-0010-hp5-moving-crossover/` |
| 2026-12-31 00:10 | P3: the same probe on the second machine | `dave-m5` · 1.79–3.10 on 15 threads (shared Mac; opportunistic) | `runs/20261231-0010-dave-m5-moving-crossover/` |
| 2026-12-31 08:49 | P3 first attempt: the base side did not compile (the new predicate test names head-only constants) | `hp5` · 0.00 | deleted; superseded by 08:54 and the head-only marker |
| 2026-12-31 08:54 | P3: `perf-ab 3407fcd`, `BenchmarkGenMovingMin/(float64\|uint32\|int64)/131072/random,w=(12\|16\|24)`, count=10, 80 ms, two layouts | `hp5` · 0.00 at start, 0.71 at the end, clean throughout | `runs/20261231-0854-perf-BenchmarkGenMovingMin…-hp5/` |
| 2026-12-31 09:01 | `Range`: `perf-ab 3407fcd`, `^BenchmarkGenRange`, count=10, 80 ms, two layouts | `hp5` · 0.08 at start, 0.89 at the end, clean throughout | `runs/20261231-0901-perf-BenchmarkGenRange-hp5/` |
