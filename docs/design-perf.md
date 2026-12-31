# Design: algorithmic performance work for `stats/gen`

Branch: `generics-design` · Status: proposed · Created 2026-12-30

Sources of truth, in precedence order:

1. This document — what each optimisation must do and must not
   change (§3 principles, §5 designs, §7 acceptance targets).
2. `docs/perf-implementation-plan.md` — the order of work and the
   done-when gate for each work package.
3. `docs/perf-progress.md` — live status against that plan.
4. `docs/design-generics.md` and `docs/design-benchmarks.md` — the
   semantics (`gen` must keep) and the measurement rules (load,
   tiers, benchstat) this work inherits unchanged.

## 1. Purpose

Commit `1fb911c` replaced the per-window scan in `MovingMin` and
`MovingMax` with a monotonic deque and made a 1,000-wide window 37–58
times faster, with every returned value bit-identical to before. It
showed that the largest wins left in `stats` are not loop tuning but
*algorithms*: places where the code does O(n²), or O(n·w), or sorts
the same data nine times, when the answer can be had exactly in
O(n log n), O(n), or one sort.

This document designs that work: it finds every such place, decides
for each one whether an exact faster algorithm exists, specifies it,
and fixes — before any code is written — how it is proven correct
and how it is measured.

## 2. Goals and non-goals

### Goals

- Every optimisation in `gen` returns **bit-identical values** to
  the current implementation on every input, and keeps the same
  errors, the same input purity, and — unless the design says so
  and justifies it — the same allocation count.
- Each win is **measured on an idle machine, base against head**, and
  its crossover and every cost are stated in the code and the results.
- Each win is **guarded**: after it lands, a permanent benchmark
  cell exercises the new path, so a later regression is caught by an
  acceptance run.
- Root-package wins that cannot be had through `gen` are written up
  as upstream proposals, separate from this PR.

### Non-goals

- Any change to root production code in this PR (`docs/upstream-pr.md`
  §5 still holds).
- Floating-point re-association: sliding, fused, or one-pass
  formulas that change which operations happen in which order.
  Faster-but-different numbers are not an optimisation here.
- Micro-tuning of loops (unrolling, bounds-check hoisting). It is
  measured in nanoseconds and disappears between compiler versions.
- New API surface. Every change lives inside an existing function.

## 3. Principles

An item is in scope only if all four hold.

1. **Exact.** For every input — random, sorted, reversed, all-equal,
   heavy ties, NaN payloads, signed zeros, ±Inf, extreme magnitudes,
   empty, single-element — the result is bitwise equal to today's.
   Where exactness rests on an argument, the argument is written down
   (§5) and the oracle (§6) is built to attack it.
2. **Structural.** It removes work: a pass, a sort, a factor of n.
3. **Measured idle, in more than one code layout.** Base against
   head on hp5 (or another machine at load below 0.5× its thread
   count), count=10, the same test files on both revisions, in two
   code layouts, `benchstat` for the verdict. A run that started
   loaded cannot supply the cited numbers (`docs/bench/load-audit.md`).
   A tight kernel's time depends on where the linker places it — on
   hp5 the moving-extrema deque, unchanged, runs 58% slower in one
   test binary than in another — so a comparison made in one layout
   can flatter or punish either side by tens of percent. The
   harness re-runs each pair with a padding function injected on
   both sides and flags every cell whose ratio moves by more than
   ten points; such a cell is quoted as a range.
4. **Guarded.** Permanent benchmark cells cover the new path. The
   deque commit is the cautionary example: nothing in suites 1–6
   exercises window ≥ 32, so its 58× win is currently unguarded.

One rule from the generics work carries over: **the straightforward
implementation stays in the file** as the reference the oracle
compares against, behind the crossover predicate, not deleted.

## 4. Where the wins are

Every function in `gen` and in the root package it delegates to was
read for its complexity class. `n` is the input length, `w` a window
width, `p` the number of percentiles requested.

| # | Function | Today | Available | Exact | Expected |
| --- | --- | --- | --- | --- | --- |
| A1 | `KendallTau` | O(n²): every pair compared | O(n log n) merge counting | yes (§5.1) | n=1M: 690 s → seconds |
| A2 | `Describe` | copy + sort **per requested percentile** (9 by default) | one sort; every percentile read from it | yes (§5.2) | 4–8× at every size |
| A3 | `Median`, `Percentile`, `PercentileNearestRank` | copy + full sort | copy + selection | yes (§5.3) | 2–5× |
| A4 | `MovingMedian` | copy + sort per window | two heaps with lazy deletion | yes (§5.4) | 10–50× at wide windows |
| A5 | `Range` | two passes (`Max`, then `Min`) | one pass | yes (§5.5) | ~45% |
| A6 | `MovingMin`/`MovingMax` | deque from window 32 for every type | crossover per type class | no change to values | 2–2.5× recovered at windows 16–31 |
| B1 | `MovingSum` (integer types) | O(n·w) | O(n) sliding sum | yes for integers only (§5.7) | large at wide windows |
| B2 | `Correlation`, `CoefficientOfVariation`, skewness family | 4–7 passes, a mean recomputed in each | 2 passes | yes — but upstream (§5.8) | 1.5–2× at small n |
| B3 | `Histogram` | binary search through a closure per element | O(1) index with exact correction | yes — upstream (§5.8) | ~60% at n=1M |
| B4 | `Sample` without replacement | `Perm(n)`: O(n) for k of n | partial Fisher–Yates, O(k) | random output changes — upstream | ~1000× when k ≪ n |

Rejected at triage — no exact faster form exists:

| # | Function | Tempting alternative | Why rejected |
| --- | --- | --- | --- |
| C1 | `Mode` | map-based O(n) | NaN keys do not compare equal and the allocation profile changes |
| C2 | variance and deviation family | Welford one-pass | different rounding — a different number |
| C3 | `MovingAverage`, `MovingStdDev`, float `MovingSum` | sliding window | float re-association |

## 5. Designs

### 5.1 A1 — `KendallTau` in O(n log n)

**Today.** `gen.KendallTau[T Float]` converts both inputs to `float64`
and calls root, which classifies all n(n−1)/2 pairs in a double
loop. At n = 1M that is 5×10¹¹ pair tests; the recorded time on `l`
is 690 s per call.

**Root's rule, to be preserved exactly.** For a pair i < j, with
`dx = x[i] − x[j]` and `dy = y[i] − y[j]`:

| condition | counted as |
| --- | --- |
| `dx == 0` and `dy == 0` | nothing |
| `dx == 0` | tied-x |
| `dy == 0` | tied-y |
| `(dx > 0) == (dy > 0)` | concordant |
| otherwise | discordant |

NaNs are screened first (result NaN). The four counts are exact
integers, converted to `float64` only at the end; below 2^53 that
conversion is exact, and n would have to exceed 10^8 to approach it.
**So any algorithm that produces the same four integers produces the
same `float64`, bit for bit.**

**The infinity quirk.** "Tie" means `dx == 0`. For two equal
infinities `Inf − Inf` is NaN, so such a pair is *not* a tie: `dx == 0`
is false and `dx > 0` is false, and the pair is classified as if
`x[i] < x[j]` — for both orders of i and j. A comparison-based
rewrite would naturally call it a tie and give a different answer.
The design mirrors the subtraction rule; the oracle's infinity
pattern exists to catch a slip.

**Algorithm.** For n above a crossover N₀ (delegation to root, as
today, at or below it):

1. Pre-screen exactly as root does (empty, size mismatch, n = 1, NaN).
2. Sort records `(x, y)` by x ascending, then y ascending. Elements
   with equal x form a **run**; a run is *finite* or *infinite*
   according to its x value.
3. Count over the sorted sequence, in one merge-sort pass (Knight's
   method), the strict inversions of y (`y[p] > y[q]` for positions
   p < q) and the equal-y pairs. Because y is ascending inside every
   run, all strict inversions are **cross-run**, and a cross-run pair
   has `dx < 0` under root's rule too (the sign of a difference
   agrees with the comparison whenever the two x values differ).
   For such a pair root counts discordant iff `dy > 0`, which is
   exactly `y[p] > y[q]` by comparison — equal infinities in y give
   `dy = NaN`, not `> 0`, and agree with "not an inversion".
4. Within a finite run of size m, every pair has `dx == 0`: tied-x
   unless `dy == 0` (equal *finite* y, which counts for nothing;
   equal infinite y is not `== 0` and counts as tied-x).
5. Within an infinite run, pairs are classified by index order as if
   `x[i] < x[j]`. Take the run's elements in original index order
   (a scan of the input for that infinity) and count strict
   inversions of y (→ discordant) and equal-finite-y pairs (→
   tied-y); the rest are concordant.
6. Concordant = n(n−1)/2 − (nothing) − tied-x − tied-y − discordant.
7. Finish with root's arithmetic, unchanged.

**Costs to disclose.** O(n) auxiliary memory for the records and the
merge buffer — about 48 MB at n = 1M, where root's loop uses none.
The time is ~1500× better at that size and the memory is linear and
released with the call; the trade is documented in the results.

**Bad-news patterns for the oracle and the benchmark:** all-equal x
(tie handling is the complex part), x sorted and y reversed (maximum
inversions), ±Inf in x and in y, and n just above and below N₀.

### 5.2 A2 — `Describe`: one sort for every percentile

**Today.** `Describe` calls `DescribePercentileFunc`, which computes
the six scalars (standard deviation, max, min, range, mean — about
seven passes) and then calls `Percentile[T]` **once per requested
percentile**. Each call converts the input to `float64`, scans it for
NaN, allocates a sorted copy, and sorts it. Nine percentiles: nine
conversions, nine copies, nine sorts of the same data.

**Design.** `Describe` — the default path, where the percentile
function is `gen.Percentile` — builds the `float64` image once,
sorts it once, and evaluates every requested percentile from the
sorted array with root's interpolation formula, reproduced line for
line: the `length == 1` case, the NaN rule, the percent validation
and its error order, the `c[k+1] != c[k]` guard, and the `IsInf(delta)`
branch. The six scalars are left exactly as they are.

**Why the scalars are left alone.** Root's `Mean` has an overflow
branch (re-summing with `Ldexp` when the sum overflows) and its
deviation functions use a scaled variance. A fused single pass would
mean re-deriving that hardening in `gen`, which is the one risk this
work must not take. The win in `Describe` is the sorts, and the
sorts alone are taken.

**Exactness.** Root's `Percentile` sorts this very `float64` image and
applies the same formula to it; the new code does the same operations
on the same sorted values. For every T the image is the one
`toF64` already produces (including its documented rounding for
`uint64` above 2^53), so the result equals `T(root.Percentile(...))`
bit for bit. The replica is pinned by an oracle against
`gen.Percentile[T]` over the type matrix.

**Compatibility.** `DescribePercentileFunc` with a caller-supplied
function keeps calling that function once per percentile — it is the
API's contract — and is otherwise unchanged. For `float64` input
`toF64` returns the caller's slice, so `Describe` copies before
sorting; input purity is an invariant.

**Costs.** None expected: one conversion and one copy instead of p of
each. The single-percentile case must be measured to confirm it does
not regress (P1's bad-news case).

### 5.3 A3 — selection instead of a full sort

**Today.** `Median` and `PercentileNearestRank` copy and sort, then
index one element. `Percentile` delegates to root, which copies and
sorts, then interpolates between two adjacent elements.

**Design.** Keep the copy — it is what protects the caller's input —
and find the needed order statistic(s) with an introselect on the
copy: quickselect with a median-of-three pivot (ninther for large
ranges), three-way partitioning so that duplicates and all-equal
input finish in linear time, and a depth limit past which the
remaining range is finished with `slices.Sort` — the standard
worst-case guarantee, with no hand-written heapsort to maintain.

- `Median`: odd length selects index l/2; even length selects
  l/2 − 1 and then takes the minimum of the partition above it
  (when that partition is empty every remaining value is equal, and
  the same value is used twice). `midpoint` is unchanged.
- `Percentile`: operates on a `float64` copy of the image (a fresh
  copy for `float64` input), reproducing root's formula after
  selecting index k and finding the minimum above it for `c[k+1]`.
- `PercentileNearestRank`: one selection at the computed rank.

The multi-order-statistic family (`Quartile`, `Midhinge`, `Trimean`,
`InterQuartileRange`) keeps its sort — several order statistics from
one array is what sorting is for.

**Exactness.** The k-th smallest value is the same value whether it
is found by sorting or by selecting; `Percentile` selects on the same
`float64` image root sorts and then applies the same arithmetic.

**Crossover.** Below a size S₀ the sort stays (a sort of 8–64
elements is a few hundred nanoseconds and selection has fixed
overhead). S₀ comes from the measurement, not a guess.

### 5.4 A4 — `MovingMedian` with two heaps

**Today.** For each window: NaN scan, copy, sort. O(n·w log w).

**Design.** Maintain the window's non-NaN values in two binary heaps —
a max-heap holding the smaller half and a min-heap the larger half —
with every entry carrying its input index. An element enters once and
leaves once; eviction is lazy: before a top is read, stale entries
(index ≤ i − w) are popped and the halves rebalanced. Amortised
O(log w) per step.

NaNs are never inserted. A count of NaNs in the current window is
kept as elements enter and leave; a window with any NaN yields NaN,
exactly as `Median` on that window does today.

The median is read from the two tops: for an even window
`midpoint(max of lower, min of upper)`, for an odd window the top of
the half holding the extra element.

**Exactness.** After purging, the heaps hold exactly the window's
non-NaN values, so their tops are the two middle order statistics —
the same values the sorted copy indexes today.

**Costs to disclose.** Two O(w) allocations for the heaps (the sort
path allocates only its per-window copy). Memory grows with the
window width, not n. The crossover in w and in the number of windows
is measured; below it the sort path stays.

**Bad-news patterns.** Sorted and reversed input (every element
enters the same half and must be rebalanced across), a sawtooth, and
all-equal input.

### 5.5 A5 — `Range` in one pass

**Today.** `Range` calls `Max` then `Min`: two full passes, each with
its own NaN scan.

**Design.** One pass carrying both accumulators, with the NaN rule
of `Max` and `Min` (the first NaN encountered is returned). The
result is `max − min` as today. Each accumulator sees the same
elements in the same order as the function it replaces, so both
values — and therefore their difference — are identical. The empty
input keeps returning `ErrEmptyInput`.

### 5.6 A6 — the moving-extrema crossover, and guarding the deque

The review of `1fb911c` (`docs/bench/review-moving-extrema.md`) found
the deque's time almost flat in the window (1.72 ms from 32 to 1,000
on hp5) and measured where it starts to win: between window 8 and 12
for `float64`, between 16 and 32 for `uint32`. The predicate
`window >= 32 && windows >= 64` is therefore safe but conservative.

**Design.** Measure with the deque forced on at windows 8, 12, 16, 20,
24, 28, 32 for every type in the matrix, on hp5 and m5. Set the
crossover per GC-shape class — one constant for float types, one for
integer types — at the lowest window where the deque wins by at
least 10% on both machines, keeping the predicate a two-integer
comparison. Keep `windows >= 64` unless the same measurement shows a
reason to move it.

With it: a wide-window cell in suite 2 so acceptance runs exercise
the deque, and the seeded random differential oracle from the review
committed as a permanent test.

### 5.7 B1 — `MovingSum` for integer types

A sliding sum — add the entering element, subtract the leaving one —
is O(n) instead of O(n·w). For **integers** it is exact: integer
addition is associative and associative with wrapping, so the running
sum equals the per-window sum on every input, including overflow.
For floats it is not exact and the per-window sum stays; the path is
chosen by the existing type predicate at run time, as the float
fast path already is.

### 5.8 B2–B4 — upstream proposals, not `gen` changes

Pass fusion (`Correlation` and its family), O(1) histogram binning,
and a partial shuffle in `Sample` all live in root functions that
`gen` delegates to. Implementing them natively in `gen` would turn
delegated functions into hand-written numerics for a constant-factor
gain — against the three-tier policy and the lesson of §5.2. They
are specified here so they can be proposed upstream, where `gen`
will inherit them through delegation:

- **B2 pass fusion.** `Correlation` makes about seven passes, each
  recomputing a mean. Two passes — both means together, then every
  second moment together — give the same values because each
  accumulator still sees its terms in the same order. The hardened
  `Mean` branch must be kept.
- **B3 histogram binning.** Replace the per-element binary search
  with an arithmetic index and an exact correction step (compare
  with the neighbouring edges and step until the bin agrees with
  `sort.Search`'s definition). Exact by the correction step.
- **B4 partial shuffle.** For k of n without replacement, draw k
  times from a partial Fisher–Yates instead of permuting n. The
  distribution is unchanged; the random stream is not, so seeded
  tests upstream would need updating.

The same applies to root's own `MovingMin`/`MovingMax` (the deque)
and `KendallTau` (A1): once A1 and A6 are proven in `gen`, each is a
ready upstream patch.

## 6. Test design

Each item adds tests to the existing tables and oracles
(`docs/design-generics.md` §5), in this taxonomy:

| kind | what it proves | rows |
| --- | --- | --- |
| crossover table | the fast path and the reference agree at one below, at, and one above every crossover constant | `description`, `expected`, per constant |
| adversarial fixed rows | signed zeros, NaN payloads, equal infinities, extreme magnitudes, empty and single-element input | bitwise equality where T is float |
| seeded random differential | the new path against the reference kept in the file, over random sizes, windows, and the pattern list below; PCG seeds fixed | one row per pattern and type |
| root parity (`float64`) | the `gen` result equals root's, NaN compared as NaN where gen's documented payload rule applies | per function |
| allocation profile | the allocation count the design fixes (e.g. moving extrema at one allocation up to window 64) | per constant |
| purity | the input is bitwise unchanged | every differential row |

Patterns for the random differential: random, sorted, reversed,
all-equal, sawtooth, heavy ties (alphabet of three values), NaN
payloads (two payloads), signed zeros, ±Inf, extreme magnitudes
(`Ldexp` over ±1000), all-NaN.

A shared helper builds these inputs for any `Number` from a seed, so
every item's oracle draws from the same distribution (work package
P0). Coverage of the new code must be 100% of statements — CI's
existing gate.

## 7. Benchmark design and acceptance targets

### 7.1 Base against head

Every item is measured with one procedure, `nix run .#perf-ab --
<base-rev> '<pattern>'`: the base revision and the working tree are
materialised in temporary trees with the same `gen` test files on
both sides; both run on the same idle machine, `count=10`, `-cpu 1`,
`-benchmem`, `-benchtime 80ms`; `benchstat` decides. The pair is
measured in two code layouts (principle 3) and the harness prints
each cell's ratio in both and flags the cells that move. It refuses
to call a run clean when the machine's load exceeds 0.5× its thread
count, and it records whether the head side was a committed tree.
Results land in `docs/bench/runs/<date>-perf-<pattern>-<host>/`
with `environment.txt`, the raw files and `layout-spread.txt`, and
are written up in `docs/bench/results-perf.md`.

### 7.2 Targets, registered before measurement

"Target shape" is where the design predicts the win; "must not
regress" is the shape designed to find bad news. Times are base
against head on an idle machine.

| # | item | target shape | accept if | must not regress |
| --- | --- | --- | --- | --- |
| P1 | A2 `Describe` | n=1M, 9 percentiles | ≥ 4× | n=8 with 1 percentile: ≤ +10% and ≤ +1 allocation |
| P2 | A1 `KendallTau` | n=100,000 | ≥ 50×; worst pattern (all-equal x) ≥ 10× | n ≤ N₀: noise-tied with today; memory ≤ 64 MB at n=1M |
| P3 | A6 crossover | float64, window 16 | ≥ 1.8× vs today | integer types, windows 16–31: ≤ +5% |
| P4 | A5 `Range` | n=1024 and 1M | ≥ 35% | n=8: ≤ +10% |
| P5 | A3 selection | `Median`, n=1M | ≥ 2× | n=8…64: ≤ +10%; all-equal input at n=1M: ≥ 2× |
| P6 | A4 `MovingMedian` | w=1000, n=100,000 | ≥ 10× | w=4: ≤ +10%; ≤ 3 allocations |
| P7 | B1 `MovingSum` (integers) | w=1000, n=100,000 | ≥ 20× | float types: noise-tied (same path) |

A target is met only at p < 0.05 with an interval inside ±5%.
An item that misses its target is dropped and the miss recorded —
a negative result is a result.

## 8. API and compatibility

No signatures change. No behaviour changes except speed. The
deviations `gen` already documents (zero value plus sentinel error
where root returns NaN; NaN payload returned from the input; `Mode`
never aliasing its input) are untouched, and each new path must
reproduce them exactly — they are part of what the oracles check.

## 9. Risks and mitigations

| risk | mitigation |
| --- | --- |
| A fast path silently differs on an input class nobody thought of | the reference stays in the file; seeded random differential over the eleven patterns; root parity for `float64`; CI on amd64 and arm64 |
| A rewrite reproduces hardened numerics incorrectly | it never tries: scalars are left to the functions that compute them today (§5.2); only selection, sorting and counting are rewritten |
| The infinity quirk (§5.1) is "fixed" instead of mirrored | an oracle pattern of equal infinities in x, in y, and in both; the deviation would have to be a documented decision, never an accident |
| A crossover constant is a guess | every constant is chosen from a base-versus-head measurement at the candidate values and the measurement is cited in the code comment |
| A win on the target shape hides a loss elsewhere | every target row names its bad-news shape; the acceptance tier re-measures all suites after the last item |
| Quickselect degenerates on adversarial input | three-way partitioning plus a depth limit that finishes with `slices.Sort` |
| Lazy heap deletion loses an element | the heap size invariants are asserted in debug tests; the differential oracle covers sorted, reversed, and sawtooth inputs |
| Numbers from a loaded machine | the A/B harness prints the load and refuses to label a run clean above 0.5× the machine's threads |
| A win or a loss that is only the kernel's placement in the binary | two layouts per comparison; cells whose ratio moves by more than ten points are quoted as a range (`review-moving-extrema.md`, "Code layout") |

## 10. Decisions recorded up front

- **Exactness over speed.** A 10× win that changes one bit is
  rejected; a 1.2× win that changes none is accepted if it is
  structural.
- **Root stays untouched in this PR.** Root-side wins become
  upstream proposals, each seeded by the `gen` proof.
- **Delegated functions stay delegated**, with one exception: A1
  `KendallTau` becomes native in `gen`, because an asymptotic win
  cannot be had through delegation. Its correctness rests on the
  integer-count argument and the oracle, not on delegation, and the
  tier table in `docs/design-generics.md` §3.5 gains a note.
- **Every crossover is measured.** No constant in a predicate is
  chosen without the base-versus-head data that produced it.
- **The reference implementation is kept**, behind the predicate, as
  the oracle's ground truth.

## 11. Open questions

- **A1 memory.** Records plus merge buffer are ~48 MB at n=1M. If
  that matters, sort an index permutation instead (about half the
  memory, slower key lookups) — decide after the first measurement.
- **A3 crossover shape.** Is S₀ better expressed in elements or does
  selection win everywhere above 8? The measurement decides.
- **The deque's placement sensitivity.** The moving-extrema kernel
  runs 1.7–2.7 ms at window 1000 depending on its code alignment on
  Zen 1. Whether the loop can be written so its speed does not
  depend on placement — without changing a single result — is a
  question for A6; it is loop tuning by the usual definition, and
  is justified here only because the win's *reproducibility* is at
  stake, not its size.
- **A4 heaps versus a sorted structure.** Two heaps with lazy
  deletion is the simple choice; a skip list or B-tree gives O(log w)
  with no rebalancing but far more code. Start with heaps.
- **Upstream appetite.** Which of B2–B4, and the root ports of A1
  and A6, upstream wants is not knowable from here; each proposal is
  written to stand alone.
