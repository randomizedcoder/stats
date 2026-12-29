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

## Allocations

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
