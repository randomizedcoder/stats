# Phase 2 results — Tier 1 remainder (suite 2)

Acceptance run of suite 2 (`BenchmarkGen{CumulativeSum,CumulativeMin,
Diff,Range,Clip,Winsorize,PercentileNearestRank,ChebyshevDistance,
Product}`), count=10, `-benchtime 1s`, `-cpu 1`. Suite 2 uses the
reduced type matrix ({float64, uint32, int64} + `root` +
`manual-uint32` where the conversion story applies — recorded in
`gen/bench2_test.go`); full-matrix type claims rest on suite 1.

| | `l` | `dave-m5` |
| --- | --- | --- |
| Artifact | `runs/20261228-2204-l` | `runs/20261228-2246-dave-m5` |
| Rows (whole run) | 148 suite-2 cells × 10 = 1480 rows (6910 rows total incl. suites 1+3) | pending |
| Load | **load 35.90 at start (5-min 36.94, 15-min 37.27)** — heavily loaded (1.5× threads). Cells with a benchstat interval ≥ ±10 % are inconclusive on l — see `load-audit.md`; a clean suite-1/2 re-run is queued | load 2.62 at start, falling |

**Design coverage note:** Euclidean/Manhattan/Minkowski distances and
the Sample family are not benchmark families — they share
ChebyshevDistance's scan shape (or, for Sample, are
allocation-dominated); their correctness is fully covered by tables,
parity, and purity tests. ChebyshevDistance carries the distance
benchmark weight because it is the one with the wraparound-safe
subtraction idiom worth timing.

## H1 extension — Tier 1 remainder `[T]` vs the manual dance: PASS

The three suite-2 families with a manual arm, `l`, random pattern:

| family | n=8 | n=1024 | n=131072 | n=1048576 |
| --- | --- | --- | --- | --- |
| CumulativeSum | −57.1% | −63.0% | −56.6% | −60.4% |
| Product | −83.9% | −64.4% | −64.8% | −73.0% |
| Range | −66.6% | −55.5% | −50.5% | −56.4% |

All cells p=0.000 (n=10). Paired geomean **−60.4%**, in line with
phase 1's suite-1 geomean of −63.6%: the native-kernel win is not a
suite-1 artifact. dave-m5 column: pending its run's completion.

## H2 extension — Tier 1 remainder `[float64]` vs root: PASS with one flagged cell

Root vs gen[float64] across suite 2: 21 of 32 cells noise-tied, the
rest within ±7% — except one:

| ChebyshevDistance, `l` | n=8 | n=1024 | n=131072 | n=1048576 |
| --- | --- | --- | --- | --- |
| root vs gen[float64] | +45.0% | +28.1% | **+174.2%** | **+162.8%** |

(p=0.000, n=10, variance low — this is real, not noise.) The per-
element gap was a constant ~0.8 ns across sizes, confirmed on m5
(pre-fix: +34%/+147% at 131k/1M): the wraparound-safe
`if a >= b { a-b } else { b-a }` costs a compare+select per element
over root's single-instruction `math.Abs`. **Fix implemented and
verified** (`638d9bc`): floats take a widened `math.Abs` loop
(hoisted `isFloatType[T]()` branch — the difference of two
float32s is exact in float64, so no values move); integers keep
the wraparound-safe conditional. Post-fix m5
(`runs/20261229-0940-dave-m5`): **noise-tied at every size**
(+1.6% at n=8, ~ at 1k/131k/1M). The `l` column runs in its next
pass.

Everything else in suite 2 — CumulativeSum, CumulativeMin, Diff,
Clip, Winsorize, PercentileNearestRank, Product — is noise-tied
within phase 1's H2 band.

m5 column (pre-fix, `runs/20261228-2246-dave-m5`): H1-extension
−3…−77% (CumulativeSum's 131k cell only −3.2% — arm64's cheap
conversions shrink the manual arm's penalty; every cell still
favors gen, p=0.000); Chebyshev confirmed; the rest tied.

## hp5 column (clean x86) — 2026-12-29

`runs/20261229-1940-hp5`, load 0.08 before start, 0 of 691 cells
with a per-iteration range above 1.10×. This is the x86 column the
loaded `l` runs could not provide.

- **H1 extension** — gen[uint32] vs `manual-uint32` over all 37
  suite-2 cells: −57.9% … −85.7%, every cell favouring gen
  (p=0.000). PASS, no exceptions.
- **H2 extension** — gen[float64] vs root over the same 37 cells:
  14 noise-tied, 14 within ±5%, 6 in 5–15%, 3 beyond 15%. Cells
  beyond ±5%:

  | Cell | root | gen[float64] | delta | reading |
  | --- | --- | --- | --- | --- |
  | `MovingMin/1024` | 14.78 µs | 11.86 µs | **−19.7%** | root's per-window `Min` calls `input.Get(i)` 2–3× per element through the `Float64Data` interface; gen ranges over the slice. The dispatch cost the design predicted (§2), in gen's favour |
  | `MovingSum/1024` | 5.22 µs | 6.17 µs | **+18.2%** | root's `Sum` is inlinable and vanishes into its window loop; the generic `Sum[T]` is never inlined, so each window pays a real call through its dictionary. The one structural cost in the suite; m5 shows the same sign (+10%) |
  | `MovingMedian/1024` | 95.5 µs | 86.0 µs | −10.0% | same mechanism as `MovingMin` (per-window `Median`) |
  | `Clip/1024`, `/131072`, `/1M` | | | −8.2%, −5.1%, −5.4% | gen faster; not attributed (line-for-line algorithm) |
  | `ChebyshevDistance/8` | 20.66 ns | 22.80 ns | +10.4% | +2.1 ns fixed cost of the hoisted float-branch check; tied at every n ≥ 1024 (131k: +2.0%, 1M: +1.2%) — the fix holds on a third x86 microarchitecture |
  | `Range/8` | 28.5 ns | 23.9 ns | −16.0% | gen faster, n=8 only |
  | `Product/8` | 8.72 ns | 8.01 ns | −8.1% | gen faster, n=8 only |

  Every n ≥ 1024 cell is a tie or within ±10% except the two
  moving-window cells, which are explained above and in the
  deviations list. The `l` ChebyshevDistance column (+174%/+163%
  pre-fix) is superseded: **+2.0% / +1.2% post-fix on clean x86.**


Tier 1 scan families allocate 0 (pinned by
`purity2_test.go`/`TestGenWP4AllocFree`: Range, Product,
ChebyshevDistance; the cumulative and diff families are pinned by
suite-1-style `assertNoAlloc` rows). PercentileNearestRank and
Winsorize match root's sort/alloc profile by construction (they sort
a copy). No allocation deltas vs root appeared in any suite-2 cell.

## Scoreboard

| hypothesis | verdict |
| --- | --- |
| H1 (suite-2 extension) | PASS on `l` (−50%…−84% per cell, paired geomean −60.4%); m5 pending |
| H2 (suite-2 extension) | PASS with ChebyshevDistance flagged (+28%…+174% on l, kernel-shape cause identified, fix filed) |
| H5 (allocs) | PASS — 0 for scans, root's profile for sort-bound |

## Follow-ups

- ChebyshevDistance float-path hoisting (after m5 confirmation).
- Sample/other distances: covered by tests, not benchmarked (by
  design); note recorded here so the omission is a decision, not an
  oversight.

## One-pass generic rolling extrema

`gen.MovingMin` and `gen.MovingMax` use a monotonic deque for windows of at
least 32 elements when there are at least 64 complete windows. The deque
retains the earliest tied value, including signed zeros and distinct NaN
payloads. It adapts the one-pass approach in [upstream PR #201](https://github.com/montanaflynn/stats/pull/201).

The table compares the previous generic scan at `8915ba4` with the deque on
100,000 random values. Times are medians for a 1,000-element window.

| Function and type | Per-window scan | One pass | Speedup |
| --- | ---: | ---: | ---: |
| `MovingMin[float64]` | 133.6 ms | 1.63 ms | 82× |
| `MovingMax[float64]` | 125.5 ms | 1.76 ms | 71× |
| `MovingMin[uint32]` | 86.0 ms | 1.47 ms | 59× |
| `MovingMax[uint32]` | 62.5 ms | 1.69 ms | 37× |

Go 1.27.4 on linux/amd64, Threadripper PRO 3945WX, CPU 0 pinned,
`performance` governor. Ten samples per cell with alternating before/after
order and 80 ms per sample. System load was high (one-minute load 39.24 to
41.41 on 24 logical CPUs) and several timing intervals were wide. Treat the
ratios as indicative. The random window-1,000 samples separated in all four
cases (`p < 0.001`).

Random inputs at window 32 took 20–76% less time. At windows 3 and 16,
all eight comparisons stayed within measurement noise. At window 1,000
with a NaN every 50 readings, the deque took 73–74% less time. An all-NaN
input was 2.8–3.0× slower because the old scan returns the first value for
every window without building candidates. A deque of up to 64 indexes
uses stack storage. At window 1,000 the new path adds one allocation and
8 KiB per call on this host.

Run `go test ./gen -run '^$' -bench '^BenchmarkMovingExtrema$' -benchmem -benchtime=80ms -count=10 -cpu=1`
on both revisions with the same benchmark file. Local raw samples and the
comparison are under `runs/20261230-1622-l-moving-deque/`.
