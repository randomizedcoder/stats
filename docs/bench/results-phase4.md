# Phase 4 results — Tier 3 Float-only functions (suite 4) + case study

Suite 4 (`BenchmarkGen{Entropy,Sigmoid,SoftMax,Correlation,Spearman,
KendallTau,AutoCorrelation,LinearRegression}`, arms
`{float64, float32}` + `root` + `manual-float32`) and suite 6 (the
case study), from dave-m5's run `runs/20261228-2246-dave-m5`
(count=10, load 2.62 falling at start — the Mac was in use, numbers
are opportunistic). **`l`'s replication is still running** (its
KendallTau n=1M cells take ~40 min per iteration on the pinned
core); this file records m5's data now and the l column when the run
lands. Numbers are pre-fast-path (the converters' float64 fast path
and monomorphic loops landed after this binary was built); the
post-fix re-run updates the affected cells.

## H3 extension — Tier 3 `[float32]` vs manual: PASS (with one flagged family)

gen[float32] vs manual-float32 (convert → root → convert), m5:

| family | n=8 | n=1024 | n=1048576 |
| --- | --- | --- | --- |
| Entropy | ~ (+1%) | ~ | ~ |
| Sigmoid | ~ | ~ | ~ |
| SoftMax | ~ | ~ | ~ |
| Correlation | ~ | ~ | ~ |
| Spearman | ~ | ~ | ~ |
| KendallTau | ~ | ~ | ~ |
| AutoCorrelation | ~ | ~ | ~ |
| LinearRegression | ~ | **+19%** | +12% |

Tier 3 `[float32]` matches the manual dance for every family except
LinearRegression: `seriesToF64`/`seriesFromF64` convert
`[]Coordinate[T]` structs with their own generic loops, which
`toF64`'s monomorphic dispatch does not cover — the same
shape-stencil tax measured in phase 3, on the struct path.
**Follow-up filed:** route the series conversion through the same
per-type dispatch (or a widened-loop variant) — mechanical, but
landed separately so this file records what was measured.

## H4 extension — Tier 3 `[float64]` vs root (pre-fast-path)

| family | n=1024 delta | n=1048576 delta |
| --- | --- | --- |
| Entropy | +13% | +4% |
| Sigmoid | +43% | +22% |
| SoftMax | +19% | +9% |
| Correlation | +13% | +4% |
| Spearman | ~ | ~ |
| KendallTau | +1.4% | **+1.1%** |
| AutoCorrelation | +17% | +7% |
| LinearRegression | +46% | +25% |

Same shape as phase 3: slice-returning delegations (Sigmoid,
SoftMax, LinearRegression) pay both conversion copies; scalar
returns pay one; the O(n²) KendallTau amortizes everything (335 s
per op at n=1M — root's KendallTau is quadratic — and gen is
within 1.1% for the whole five-minute measurement). The float64
fast path removes the gen[float64] column's copies entirely; the
re-run re-measures.

## Suite 6 — the case study (m5)

The table for the upstream PR description.

**Median of a uint32 sensor array** — `gen.Median[uint32]` (native
kernel) vs the manual convert → root → convert dance:

| n | manual | gen | delta |
| --- | --- | --- | --- |
| 8 | 43.46n | 23.62n | **−45.6%** |
| 1024 | 11.12µ | 8.30µ | **−25.4%** |
| 1048576 | 62.50m | 50.47m | **−19.3%** |

**float32 pipeline** (mean → stdev → z-score), three arms:
float32-pipeline (gen calls, stays float32 at every boundary),
manual-float32-pipeline (convert once, run root, convert back
once), float64-pipeline (the no-conversion floor):

| n | float64 floor | manual f32 | gen f32 | gen vs manual |
| --- | --- | --- | --- | --- |
| 8 | 28.43n | 42.15n | 60.47n | +43.5% |
| 1024 | 3.508µ | 3.844µ | 4.541µ | +18.1% |
| 1048576 | 3.234m | 3.552m | 3.908m | +10.0% |

The honest reading: for a *multi-step* pipeline of Tier 2 calls,
gen's per-call conversion costs more than one manual conversion up
front — 2 round trips vs 1 (the z-score step in both arms is a
plain loop). gen wins the single-call story decisively (the median
table) and loses the hand-optimized multi-step story modestly; the
monomorphic-loop fix (in the re-run) narrows but does not remove
the per-call conversion, by design. Users who need the floor
convert once and call root — the package doc says so.

## Scoreboard additions

| hypothesis | verdict |
| --- | --- |
| H3 (Tier 3) | PASS on m5 (all families ~ except LinearRegression +19%, struct-conversion follow-up filed); l pending |
| H4 (Tier 3) | pre-fast-path: +1%…+46% by conversion count, as predicted; post-fix re-run pending |

## Follow-ups

- `seriesToF64`/`seriesFromF64` monomorphic dispatch (LinearRegression gap).
- l column for all tables when its run completes.
- Post-fix re-run columns (suite 3 running on m5 at the time of
  writing; suite 4 to follow).
