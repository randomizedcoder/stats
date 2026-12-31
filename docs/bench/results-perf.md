# Algorithmic performance results

One row per work package of `perf-implementation-plan.md`. Every
number is head against base on an idle machine through the harness
(`nix run .#perf-ab -- <base-rev> '<pattern>'`): the same test
files on both sides, count=10, `-cpu 1`, two code layouts, the
`benchstat` verdict. "Old" is the base revision named in the run,
"new" the commit named in the row. A cell is quoted as a range when
its ratio moves by more than ten points between the layouts
(`load-audit.md`, rule 4).

| Item | Target | Measured on hp5 | Verdict | Commit | Run |
| --- | --- | --- | --- | --- | --- |
| P3 moving-extrema crossover per type | float64, window 16: ≥ 1.8×; integer types, windows 16–31: ≤ +5% | **1.92× / 1.88×** at window 16 (two layouts); integers 16–23 unchanged code, 24–31 on the deque: −11.5% (uint32) and −12.2% (int64) at 24 | **Kept.** Target met; the integer gain at 24 is below the run's 17-point noise floor and rests on the same-binary probe and dave-m5 (P3 below) | `24241bd` | `runs/20261231-0854-perf-…-hp5`, probes `runs/20261231-0010-{hp5,dave-m5}-moving-crossover` |
| `Range`, one pass (design target P4, landed in WP3) | n=1,024 and 1M: ≥ 35%; n=8: ≤ +10% | uint32 and int64: −40% to −46% at both sizes; float64: **−29%** at 1,024, −36% / −35% at 1M; n=8: −38% to −40% | **Kept. Partial miss:** met by the integer types and at n=8; float64 misses at 1,024 and sits on the line at 1M (P3 below) | `fa8b898` | `runs/20261231-0901-perf-BenchmarkGenRange-hp5` |
| P2 `KendallTau`, O(n log n) | n=100k: ≥ 50×; worst pattern (all-equal x) ≥ 10×; n ≤ crossover noise-tied; ≤ 64 MB at n=1M | **222×** (float64) at n=131,072; all-equal x 379×; n=8 tied; 20 MiB at n=1M; 915× at n=1M (count=1) | **Kept.** All four targets met (P2 below) | `18b3297`, `71d915f` | `runs/20261230-2151-…`, `runs/20261230-2244-…`, `runs/20261230-2311-…` (hp5) |
| P1 `Describe`, one sort | n=1M, 9 percentiles: ≥ 4×; n=8, 1 percentile: ≤ +10% and ≤ +1 allocation | **8.4×** (float64) and 8.3× (uint32) on random data; 3.2× and 3.6× on sorted data; bad-news case −1.9%, 0 allocations | **Kept.** Target met on random data; on sorted data the win is bounded below 4× by the five scalar passes (P1 below) | `abd0de3` | `runs/20261230-2041-perf-BenchmarkGenDescribe-hp5` |

## P1 — `Describe` sorts the data once

Old is `7b6b8a0`, new is `abd0de3`, hp5 at load 0.08 to 1.02
(idle threshold 4.0), go 1.27.5. The old path called the delegated
`Percentile` once per requested percentile, each call converting,
scanning, copying and sorting the data again; the new path builds
the sorted `float64` image once and reads every percentile from it.
No cell moved more than 1.1 points between the two layouts, so the
figures are single numbers (layout 1 in brackets where it differs).

**Target shape — n=1,048,576, nine percentiles**

| Type, data | Old | New | Speed-up |
| --- | --- | --- | --- |
| float64, random | 1,054.5 ms | 125.3 ms | **8.4×** |
| uint32, random | 1,080.3 ms | 131.0 ms | 8.3× |
| float64, sorted | 40.3 ms | 12.5 ms | 3.2× |
| uint32, sorted | 63.3 ms | 17.6 ms | 3.6× [3.7×] |

At n=131,072 (random) the float64 speed-up is also 8.3× (88.0%
faster); at n=1024 it is 7.6× random and 3.5× sorted; at n=8 it is
3.8× (float64) and 4.2× (uint32).

**Nine percentiles now cost what one costs.** float64, n=1M,
random: one percentile 125.2 ms, nine 125.3 ms. The percentiles add
nothing to the cost of the one sort they share.

**Memory.** n=1M, nine percentiles: float64 allocates 8 MiB per call
against 72 MiB (3 allocations against 15); uint32 allocates 24 MiB
against 160 MiB (5 against 26). For `uint32` the image is the
conversion itself, sorted where it is, so even the one-percentile
case allocates one array fewer (5 against 6).

**Must-not-regress case — n=8, one percentile**

| Type, data | Old | New | Change | Allocations |
| --- | --- | --- | --- | --- |
| float64, random | 371.9 ns | 364.6 ns | −1.9% (p=0.000) | 3 → 3 |
| float64, sorted | 306.4 ns | 308.2 ns | +0.6% [+1.4%] | 3 → 3 |
| uint32, random | 451.8 ns | 392.7 ns | −13.1% | 6 → 5 |
| uint32, sorted | 408.1 ns | 351.0 ns | −14.0% | 6 → 5 |

Within the +10% allowance, with no added allocation. The uint32
gain is the array the old path copied and the new one does not.

**Finding: the win on sorted data is bounded below the target.**
`sort.Float64s` takes a cheap path on already-sorted input, so each
of the eight sorts the old path made on sorted data cost about
3.5 ms ((40.3 − 12.2) / 8) against 115 ms on random data. The
fixed cost that remains — the five summary passes, the copy and one
sort, 12.5 ms — is most of the old time on that input, and no
one-sort design can do better than about (12.2 + 8 × 3.5) / 12.5 =
3.2× there. The target was registered without naming a data
pattern; it is met on random data and not on sorted data, and the
sorted figure is bounded by construction rather than by anything
left on the table. Recorded in the tracker as a partial miss.

**Inconclusive cell.** float64, n=1M, sorted, one percentile: old
12.21 ms, new 12.77 ms in layout 0 (+4.6%, ±5–6%) and 12.53 → 12.58
in layout 1 (+0.4%). Inside the ±5% band, differing between
layouts, and with no mechanism — at one percentile both sides do
identical work — so it is recorded and not treated as a regression.

**Exactness.** Every percentile is the same `float64` bit for bit
as the delegated call returns: the image is sorted with the root
package's own sort (so the two signed zeros land in the same order)
and read with the root package's formula, expression for
expression. The oracle (`gen/describe_oracle_test.go`) holds the
straightforward implementation as its reference and agrees with it
on fixed corner cases and on random input from all eleven oracle
patterns over six types, on amd64 and on arm64 (where the compiler
may fuse multiply-add; it fuses both sides alike).

## P2 — `KendallTau` counts its pairs in O(n log n)

Old is `f50afb1`, new is `fe21132` (the count) with `71d915f` (the
all-equal-x cells), hp5 idle throughout, go 1.27.5. The old path
delegated to the root package's double loop over all n(n−1)/2 pairs;
from 256 elements the new path orders the data by x and counts each
element's pairs with the earlier runs of equal x from a rank tree
over y. Three runs, each clean:

| Run | Cells | count | Layouts |
| --- | --- | --- | --- |
| `20261230-2151-perf-BenchmarkGenKendallTauPairs-hp5` | default cells: the existing cells at 8 to 131,072, and two-variable cells at 1,024 | 10 | 2 |
| `20261230-2244-perf-…-allequalx-hp5` | all-equal x at 131,072 (`BENCH_KENDALL_FULL=1`) | 10 | 2 |
| `20261230-2311-perf-…-1048576-hp5` | the existing cells at 1,048,576 (`BENCH_KENDALL_FULL=1`) | 1 | 1 |

No cell moved more than 1.4 points between the layouts in either
two-layout run. The million-element run used a single count and a
single layout because one iteration of the base takes about 17
minutes on each of its three arms; the head side's `root` arm, which
is unchanged, takes the same again. Its ratios carry no interval.

**Target shape — x against itself, the existing cells**

| Size | Type | Old | New | Speed-up |
| --- | --- | --- | --- | --- |
| 131,072 | float64 | 15,416.8 ms | 69.5 ms | **222×** |
| 131,072 | float32 | 15,380.2 ms | 71.7 ms | 215× |
| 1,048,576 | float64 | 1,006.5 s | 1.100 s | **915×** |
| 1,048,576 | float32 | 1,035.8 s | 1.207 s | 858× |

The `root` arm is the control: 15.42 s → 15.42 s at 131,072 and
1,007.3 s → 1,005.3 s at 1,048,576, the same loop on both sides.

**Worst pattern — all-equal x.** One run of the whole length, at
131,072: float64 15,990 ms → 42.2 ms (**379×**), float32 15,967 ms →
42.3 ms, against a registered floor of 10×. The sorted count is
quickest on this input, not slowest: one run meets no per-run
overhead and its elements ask the tree only once.

**Two variables that are not the same, n=1,024**

| Relationship | Old (float64) | New | Speed-up |
| --- | --- | --- | --- |
| one a shuffle of the other | 3.099 ms | 274.5 µs | 11.3× |
| one the reverse of the other | 1.025 ms | 91.7 µs | 11.2× |
| small alphabet in both | 3.457 ms | 138.5 µs | 25.0× |

These relationships make the root package's loop mispredict (the
shuffle costs it 3.3× the same-variable case at this size), which is
why they are in the inventory.

**Memory.** The new path allocates about 20 bytes per element for
float64 (2.51 MiB at 131,072; 20.0 MiB at 1,048,576 in 4
allocations) and 36 MiB at 1,048,576 for float32, against the
registered limit of 64 MB. The old path allocated nothing for
float64.

**Crossover.** `BenchmarkKendallCrossover` times the two kernels on
the same data, count=10, one CPU, on hp5
(`runs/20261230-2110-hp5-kendall-crossover/`):

| n | y = x | reversed | shuffled | small alphabet |
| --- | --- | --- | --- | --- |
| 128 | loop 15.7 µs, count 19.8 µs | loop 17.2, count 10.2 | loop 42.7, count 20.5 | loop 34.1, count 14.8 |
| 256 | loop 61.4 µs, count 47.4 µs | loop 66.5, count 21.5 | loop 188.0, count 48.8 | loop 168.1, count 30.2 |

256 is the smallest size at which the count is faster on every
pattern: 23% on the loop's best case (a variable against itself),
68%, 74% and 82% on the others. At 128 it is 26% slower than the
loop on the best case, so the crossover lies between the two and
`kendallCrossoverN` is 256.

**Must-not-regress case — n ≤ crossover.** Below 256 both sides run
the same delegated call. At n=8: float64 103.1 → 103.0 ns, tied
(p=0.591); float32 180.6 → 181.7 ns (+1.2 ns, p=0.001), the one
comparison the new function makes before delegating.

**Exactness.** The counts are exact integers and the closing
arithmetic is the root package's, expression for expression, so the
result is the same `float64` bit for bit. Two of the root package's
rules that a comparison-based rewrite would miss are mirrored: two
equal infinities are not a tie (their difference is NaN), so a run
of equal infinities in x is classified by index order, and pairs
with equal infinities in y and differing x are discordant when x is
larger at the earlier index — a rule the design did not list and
the oracle's fixed cases forced into the light. The oracle holds
the root package's function as its reference on 33 fixed cases read
both ways and on random input from every pairing of the eleven
oracle patterns at every size to 300 and at 1,000 to 4,096 on a
subset, on amd64 and on arm64; it found two bugs before the count
was right (pairs of equal y within a run, and concordant pairs
counted twice).

## P3 — the moving-extrema crossover per type; `Range` in one pass

### The crossover (A6)

Old is `3407fcd`, whose predicate switched to the deque at window 32
for every type; new is `24241bd`, which switches at 12 for floats and
24 for integers over 64 or more complete windows. hp5 idle
throughout, go 1.27.5. The deque itself is unchanged.

**Choosing the constants: the probe.** `BenchmarkMovingCrossover`
times a scan of every window — one call to `Min` per output value,
the loop `MovingMin` runs when the deque is off — against
`movingExtreme`, on the same data in one binary: 100,000 elements,
moving minimum, every predeclared number type, count=10, 300 ms.
Two machines: hp5, idle (load 0.00 → 1.00, its own thread);
dave-m5, opportunistic — a shared Mac, load 1.8 to 3.1 on 15
threads. Each cell is the deque's time against the scan's; negative
is faster.

hp5 (`runs/20261231-0010-hp5-moving-crossover`):

| Window | float64 | float32 | int64 | uint64 | int32 | uint32 | int8 | uint8 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 8 | +8% | 0% | +105% | +82% | +69% | +69% | +20% | +1% |
| 12 | −28% | −36% | +51% | +33% | +45% | +45% | −23% | −34% |
| 16 | −49% | −53% | +18% | +1% | +5% | +6% | −48% | −55% |
| 20 | −56% | −58% | −4% | −16% | −12% | −12% | −56% | −63% |
| 24 | −61% | −62% | −20% | −28% | −25% | −25% | −60% | −68% |
| 32 | −67% | −67% | −41% | −44% | −43% | −43% | −69% | −73% |

dave-m5 (`runs/20261231-0010-dave-m5-moving-crossover`):

| Window | float64 | float32 | int64 | uint64 | int32 | uint32 | int8 | uint8 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 8 | −29% | −24% | +57% | +55% | +57% | +52% | +49% | +57% |
| 12 | −51% | −47% | +25% | +24% | +23% | +31% | +26% | +27% |
| 16 | −62% | −58% | +6% | +13% | −1% | +2% | 0% | +1% |
| 20 | −71% | −71% | −8% | −8% | −6% | −13% | −17% | −19% |
| 24 | −75% | −74% | −24% | −22% | −24% | −23% | −33% | −34% |
| 32 | −83% | −82% | −39% | −37% | −41% | −41% | −51% | −56% |

The rule, set by the design: the lowest window at which the deque
wins by at least 10% on both machines, for every type in the class.
Floats: **12** (float64 and float32, −28% to −51% at 12; at 8 the
deque loses 8% for float64 on hp5). Integers: **24**. The 64-bit
types are the slowest to win: at window 20 int64 gains 4% on hp5
and 8% on dave-m5, uint64 16% and 8%; at 24 they gain 20–28% and
22–24%. The narrower integers would tolerate 20 (12% to 63% on hp5),
but the design fixes one constant per class and 24 is safe for all.

**Target — float64, window 16: ≥ 1.8×.** Run
`20261231-0854-perf-BenchmarkGenMovingMinfloat64uint32int64131072randomw121624-hp5`:
the permanent cells added at windows 12, 16 and 24 over 131,072
elements, count=10, two layouts, clean. Old scans at all three
windows; new uses the deque for float64 at all three and for the
integer types at 24 only.

| Cell | Old (scan) | New | Layout 0 | Layout 1 |
| --- | --- | --- | --- | --- |
| float64, window 12 | 3.12 / 2.97 ms | 2.34 ms | −24.8% | −20.9% |
| float64, window 16 | 4.49 / 4.42 ms | 2.34 ms | **−47.8% (1.92×)** | **−46.6% (1.88×)** |
| float64, window 24 | 6.28 / 6.14 ms | 2.33 ms | −62.8% | −61.8% |
| uint32, window 24 | 2.28 ms | 2.02 ms | −11.5% | −11.5% |
| int64, window 24 | 2.38 ms | 2.08 ms | −12.2% | −12.2% |

**Must-not-regress — integer types, windows 16–31: ≤ +5%.** From 16
to 23 both sides run the same scan; from 24 to 31 the deque takes
over, and window 24 is its worst case there: −11.5% (uint32) and
−12.2% (int64) in both layouts, growing to −41% to −44% at window 32
in the probe. No window in the range regresses.

**The controls moved, which sets the noise floor.** The integer cells
at windows 12 and 16 have identical code on both sides, yet they
moved: uint32 at 12 by +17.3% / −0.1% and at 16 by +17.0% / −1.2%;
int64 at 12 by +0.2% / +14.1% and at 16 by −0.4% / +17.2%. The base
figures are the same in both layouts to three digits (1.148 and
1.148 ms; 1.537 and 1.536; 1.253 and 1.243; 1.637 and 1.633), so the
swing is where the head binary's scan loop happens to land, not the
change. Two consequences:

- A cross-binary difference under about 17 points on hp5 is
  inconclusive for these cells. The float64 gains (21 to 63 points)
  clear it in both layouts; the integer gain at 24 (11.5% to 12.2%)
  does not, and rests on the same-binary probe and dave-m5
  (`load-audit.md`, rule 5).
- The open question from P0 — whether the deque could be made
  placement-insensitive — is answered: the unchanged scan loop is
  as placement-sensitive as the deque on this Zen 1 machine. It is a
  property of tight loops here, not of the deque, so no code was
  changed for it.

**Exactness.** The deque is the same function; only the window at
which it is chosen changed. The oracle sweeps
(`moving_extreme_test.go`, `moving_extreme_random_test.go`: 22,000
seeded trials against the per-window scalar reference, bitwise) now
straddle both constants — windows 11, 12, 13, 23, 24 and 25 — and
`TestUseMovingDeque` pins the switch for a float and an integer
type at both constants and at 64 complete windows.

### `Range` in one pass (A5)

Old is `3407fcd` (`Max`, then `Min`: two passes, two NaN scans);
new is `fa8b898` (one pass carrying both accumulators). Run
`20261231-0901-perf-BenchmarkGenRange-hp5`, hp5 idle throughout
(load 0.08 to 0.89), count=10, two layouts, 200 cells; the largest
spread between layouts is 5.9 points, so no cell is layout-sensitive.
The unchanged arms (`root`, `manual-uint32`) sit at −1.6% to +4.5%.

| n | float64 | uint32 | int64 |
| --- | --- | --- | --- |
| 8 | 24.2 → 14.5 ns (−40%) | 14.6 → 9.0 ns (−39%) | 14.9 → 9.2 ns (−38%) |
| 1,024 | 2.08 → 1.48 µs (−29%) | 1.60 → 0.87 µs (−45%) | 1.73 → 0.95 µs (−45%) |
| 131,072 | 256 → 178 µs (−30%) | 203 → 111 µs (−45%) | 220 → 120 µs (−45%) |
| 1,048,576 | 2.37 → 1.52 ms (−36%) | 1.65 → 0.90 ms (−46%) | 1.83 → 1.00 ms (−46%) |

Figures are layout 0; layout 1 agrees within 6 points on every
cell.

**Target (design §7, P4) — n=1,024 and 1M: ≥ 35%; n=8: ≤ +10%.**

| Arm | n=8 | n=1,024 | n=1,048,576 | Verdict |
| --- | --- | --- | --- | --- |
| uint32 | −39% / −42% | −45% / −40% | −46% / −41% | Met |
| int64 | −38% / −36% | −45% / −45% | −46% / −46% | Met |
| float64 | −40% / −37% | **−29% / −28%** | −36% / −35% | n=8 met; **1,024 missed**; 1M on the line (35.7% in one layout, 34.6% in the other) |

A partial miss, recorded as such. The design's estimate of about
45% holds for the integer types. Float64 gains less, and the bound
is in the loop itself: the integer loop drops its NaN test at
compile time, so halving the passes removes close to half of what
it does per element, whereas the float64 loop keeps its NaN test
and both comparisons — three of the four comparisons it made per
element across the two passes. Where those dominate, at 1,024
elements, it saves about 29%; at a million, where reading the data
once instead of twice also counts, about 35%. The remaining step —
skipping the second comparison when the first succeeds — would fire
rarely on random data and is loop micro-tuning, which this work
excludes.

**Exactness.** `Max` and `Min` each return the first NaN they meet,
as it is, so the old `Range` returned that NaN less itself; the new
one returns exactly that on meeting the first NaN. Otherwise the
comparisons are the same, in the same order, on the same elements,
so each extreme is kept exactly as `Max` and `Min` keep theirs —
the first of equal values, including signed zeros. The oracle
(`gen/range_oracle_test.go`) keeps the two-pass function as its
reference: 17 fixed rows (empty, single, NaN payloads alone and as
the first of two, signed zeros in both orders, infinities, extreme
magnitudes) and random input from the eleven oracle patterns for
eight types at lengths 0 to 300, compared bitwise, input checked
unchanged. It ran against the old code before the change.
