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

## Post-fix re-run (m5, `runs/20261229-0850` + `runs/20261229-0940`)

With the fast path, monomorphic loops, and the series conversion
fix in the binary:

**H4 extension — Tier 3 `[float64]` vs root: PASSES.** Every
family noise-tied or within ±0.5% at n ≥ 1024 (Entropy ~, Sigmoid
+0.2%, SoftMax ~, Correlation −0.3%, Spearman ~, AutoCorrelation
~); n=8 cells pay the ~1 ns dispatch (+2…+8%), as in suite 3.

**LinearRegression stays +15…+46%, by construction.** The series
conversion cannot take an aliasing fast path:
`gen.Series[float64]` and root's `stats.Series` are distinct named
types over distinct named element structs, so converting between
them is a mandatory field-wise copy, twice (in and out). The
monomorphic loops (`638d9bc`) removed the shape-stencil tax but
not the copies — measured +44.0% at n=1k with the dispatch inert
(the first switch cased on `[]Coordinate[float64]`, which never
matches a `Series[float64]` dynamic type — fixed and re-measured:
+44.6%, `runs/20261229-1014-dave-m5`; within noise of the inert
version, confirming the copies dominate). This is the delegation
cost of a struct-typed family, disclosed as the design's boundary
rather than papered over: the values and error semantics are
root's, and the allocation profile is root's plus exactly the two
series copies.

**Case study post-fix:** median-of-uint32 −21…−47% (stable across
pre/post-fix — Tier 1 unaffected by the converter changes);
float32 pipeline vs manual +9/+18/+42% at 1M/1k/8 — marginally
better than pre-fix (+10/+18/+43%), the structural two-vs-one
conversions unchanged.

**Matrix (valid `uint` rows, `randValue` fix `ed38e95`):** `uint`
now sits with the pack (Min 445 ns class, Median 8.5 µs, Mode
9.0 µs — indistinguishable from uint32/uint64), and
`Mean/float64` shows the fast path directly: 0.5 µs vs 1.2 µs for
every other type (delegation without the copy). Full table in
`results-matrix.md`.

## Scoreboard additions

| hypothesis | verdict |
| --- | --- |
| H3 (Tier 3) | PASS post-fix (float32 ~ manual except LinearRegression, struct-copy-bound by construction; l pending) |
| H4 (Tier 3) | PASS post-fix at n ≥ 1k (all families ~ except LinearRegression, disclosed) |

## Follow-ups

- `seriesToF64`/`seriesFromF64` monomorphic dispatch (LinearRegression gap).
- l column for all tables when its run completes.
- Post-fix re-run columns (suite 3 running on m5 at the time of
  writing; suite 4 to follow).
