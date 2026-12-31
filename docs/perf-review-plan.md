# Performance review plan — where algorithmic wins apply

Written 2026-12-30 after `1fb911c` (monotonic-deque moving extrema,
37–58× at a 1,000-wide window). That commit showed the shape of a
worthwhile optimisation: a better *algorithm*, values bit-identical
to before, a measured crossover, and its costs disclosed. This plan
finds every other place in `gen` (and in root, for separate upstream
proposals) where the same kind of win is available, and fixes how
each one is tested, measured, accepted or rejected.

## 1. What counts

An item is in scope only if all four hold:

1. **Exact.** Every returned value is bit-identical to the current
   implementation for every input, including NaN payloads, signed
   zeros, infinities, equal values, and empty and single-value
   inputs. No floating-point re-association, ever: a sliding or
   fused sum is only acceptable where the arithmetic is associative
   (integers) or where each accumulator sees its terms in the same
   order as today (pass fusion).
2. **Algorithmic or structural** — it removes work (a pass, a sort,
   a factor of n), not tune a loop. Loop micro-tuning is measured in
   nanoseconds and disappears between compiler versions.
3. **Measured on an idle machine** with base against head, count=10,
   the same benchmark file on both revisions, and the worst cases
   included alongside the target shape (`docs/bench/load-audit.md`
   rules: `environment.txt` is the authority; a run that starts
   above 0.5× thread count cannot supply the cited numbers).
4. **Guarded afterwards** — cells that exercise the new path join a
   permanent benchmark suite, so a later change that regresses it
   fails an acceptance run.

Root production code stays untouched in this PR (`docs/upstream-pr.md`
§5). Anything whose win lands in root is written up as a separate
upstream proposal; if `gen` can get the same win natively, it does.

## 2. The loop — the same six steps for every item

| step | what | done when |
| --- | --- | --- |
| 1. Hypothesis | One paragraph, written before any code: current complexity, proposed complexity, why the values stay identical, the input shape that should win, and the shape that could lose. | recorded in the item's row below |
| 2. Oracle | A differential test: the new path against the straightforward reference (the current implementation, or the per-window scalar), seeded-random over sizes, windows, and the adversarial patterns (random, sorted, reversed, all-equal, heavy ties, NaN payloads, ±0, ±Inf, extreme magnitudes), plus fixed rows at every crossover constant (one below, at, one above). For `float64`, also against root. | bitwise equal on every row; table rows carry `description` and `expected` |
| 3. Prototype | Inside the existing function; no API change. Keep the old path behind the crossover predicate so small inputs are untouched. Crossover constants come from step 4's data, never a guess. | `go vet`, golangci-lint, 100% statement coverage on the new code |
| 4. Measure | hp5 (idle) base vs head with one benchmark file present on both revisions. Sizes 8 … 1M; the target shape; every worst case; allocations reported. | `benchstat`, count=10; a cell with an interval ≥ ±5% is inconclusive and re-run |
| 5. Decide | **Keep** iff: exact on all oracles; ≥ 10% faster on the target shape at p < 0.05 on the idle machine; no significant regression outside the declared crossover; any regression inside it is bounded, documented, and justified by the win. Otherwise **drop**, and record the negative result — a rejected candidate is a result, not a failure. | the tracking table has a verdict with the run id |
| 6. Land | One commit per item, conventional title (`perf(gen): …`), with: the oracle tests, permanent benchmark cells for the new path, a results section stating the crossover and every cost, and the scoreboard row. | pushed; CI green on the fork PR |

Iteration uses the dev tier (`nix run .#bench-gen-dev`, ~23 min) or a
scoped `BENCH_PAT` run for the one family; acceptance numbers come
only from the full tier on hp5.

## 3. Inventory

Every function was read for its complexity class. `n` is the input
length, `w` a window width, `p` the number of percentiles requested.

| # | Function | Today | Available | Exact? | Expected |
| --- | --- | --- | --- | --- | --- |
| A1 | `KendallTau` (root, delegated) | O(n²): every pair compared | O(n log n): merge-sort counting of the four pair classes | Yes — the four counts are exact integers; one quirk to mirror (below) | n=1M: 690 s → seconds |
| A2 | `Describe` (gen, native) | one copy + sort **per requested percentile** (9 by default), plus 7 passes for min/max/range/mean/std | one copy + sort, all percentiles read from it; two passes | Yes — same interpolation on the same sorted array; each accumulator keeps its term order | ~5–8× at every size |
| A3 | `Median`, `Percentile`, `PercentileNearestRank` | copy + full sort, O(n log n) | copy + selection (introselect), expected O(n) | Yes — the k-th smallest value is the same whether you sort or select | 2–5×; grows with n |
| A4 | `MovingMedian` (gen, native) | per window: copy + sort, O(n·w log w) | an order-statistic structure per window, O(n log w) | Yes — the two middle order statistics are unique by value; NaN count maintained per window | 10–50× at wide windows |
| A5 | `Range` (gen, native) | two passes (`Max`, then `Min`) | one pass carrying both | Yes — each accumulator sees the same elements in the same order | ~−45% |
| A6 | `MovingMin`/`MovingMax` threshold | deque from window 32, every type | crossover measured per type | — (no change to values) | float64 wins from ~window 12 (hp5), 2–2.5× left on the table at 16–31 |
| B1 | `MovingSum` (gen, native) | O(n·w) | O(n) sliding sum, integer types only | Yes for integers (addition is associative); **no** for floats — keep per-window | large at wide windows; integers only |
| B2 | `Correlation`, `CoefficientOfVariation`, skewness family (root, delegated) | 4–7 passes, each recomputing a mean | 2 passes: means together, then every second moment together | Yes — per-accumulator term order unchanged | 1.5–2× at small n |
| B3 | `Histogram` (root, delegated) | per element a binary search through a closure | O(1) index with an exact ±1 correction | Yes if the correction step is kept (rounding at bin edges) | −60% at n=1M |
| B4 | `Sample` without replacement (root) | `Perm(n)`: O(n) for `k` of `n` | partial Fisher–Yates, O(k) | Not a value question (random output); changes the random stream | ~1000× when k ≪ n |
| C1 | `Mode` | sort + scan, O(n log n) | map-based O(n) | No — NaN keys and allocation profile change | not pursued |
| C2 | variance / deviation one-pass formulas | two passes | Welford-style one pass | No — different rounding | not pursued |
| C3 | `MovingAverage`, `MovingStdDev`, float `MovingSum` | O(n·w) | sliding window | No — float re-association | not pursued (integers: see B1) |

### The KendallTau quirk

Root decides "tie" by `dx == 0` where `dx = x[i] − x[j]`. For two
equal infinities `Inf − Inf` is NaN, so the pair is **not** a tie:
it is counted as if `x[i] < x[j]`, whatever the order of i and j.
A comparison-based implementation would naturally call that a tie
and produce a different tau. The merge-counting version must mirror
the subtraction rule (or the deviation must be documented and
pinned by a test); the oracle's infinity pattern exists for exactly
this case.

## 4. Order of work

Highest expected win per unit of risk first:

1. **A2 Describe** — the simplest big win; a clean first pass
   through the six-step loop.
2. **A1 KendallTau** — the largest win in the package.
3. **A6 + the deque follow-ups** from the `1fb911c` review: type-aware
   crossover, permanent suite cells, randomised oracle.
4. **A5 Range**, **A3 selection**, **A4 MovingMedian**.
5. **B1–B3** — gen where native, otherwise written up as upstream
   proposals; **B4** last (random stream changes break seeded tests).

## 5. Tracking

| item | status | run | verdict / notes |
| --- | --- | --- | --- |
| A1 KendallTau O(n log n) | not started | — | — |
| A2 Describe single sort | not started | — | — |
| A3 selection for single order statistics | not started | — | — |
| A4 MovingMedian order-statistic structure | not started | — | — |
| A5 Range single pass | not started | — | — |
| A6 deque crossover per type; suite cells; random oracle | proposed (review of `1fb911c`) | hp5 `moving-deque` base-vs-head | crossover measured: float64 between window 8 and 12, uint32 between 16 and 32; deque already 2.4× at the first window count it is enabled |
| B1 MovingSum sliding (integers) | not started | — | — |
| B2 pass fusion (Correlation, CoV, skewness) | not started | — | — |
| B3 Histogram O(1) binning | not started | — | — |
| B4 Sample partial shuffle | not started | — | — |
| C1–C3 | rejected at triage | — | not exact (C1, C2) or float re-association (C3) |

## 6. Review record — `1fb911c` (moving extrema)

Verified on hp5 (idle, load 0.00, count=10, base `8915ba4` vs
head `1fb911c`, n=100,000 random values):

| window | float64 scan → deque | uint32 scan → deque |
| ---: | --- | --- |
| 16 | ~ (3.4 ms both) | ~ |
| 32 | 5.35 ms → 1.73 ms (3.1×) | 2.42 ms → 1.52 ms (1.6×) |
| 100 | 14.3 ms → 1.72 ms (8.3×) | 8.6 ms → 1.5 ms (5.7×) |
| 1000 | 100.8 ms → 1.73 ms (**58×**) | 83.5 ms → 1.50 ms (**56×**) |

The user's l run (load 39–41) gave 82×/71×/59×/37×; the idle run
gives the citable figures. Costs reproduce exactly: one extra
allocation above window 64 (2 vs 1; +8 KiB at window 1000), and an
all-NaN input is 3.0× slower (236 → 697 µs) because the scan
returns at each window's first element. An oracle of 1,800 seeded
random cases over seven input patterns is bitwise equal to the
scalar reference and to root for every non-NaN value.

Findings:

- **The permanent suites never run the new path** — suite 2
  benchmarks the moving families at window 4. Add a wide-window
  cell so acceptance runs guard the optimisation.
- **The crossover is safe but conservative.** The deque's time is
  almost flat in the window (1.72 ms from 32 to 1000), so for
  float64 it already wins at window 12–16; the threshold could be
  type-aware (item A6).
- The fixed-vector tests are good (bitwise, at every crossover
  constant, with signed zeros, NaN payloads, ring wrap). A seeded
  random oracle would add the long tail; it is written and passing
  (the review probe), and belongs in the tree as item A6.
- `gen.Min` returns the input's first NaN payload where root returns
  the canonical NaN — a pre-existing, documented gen behaviour that
  the deque path preserves; not introduced here.
