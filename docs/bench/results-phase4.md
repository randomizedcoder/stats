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

### `l` column (post-fix, `runs/20261229-1523-l`)

**Median of a uint32 sensor array**, amd64:

| n | manual | gen | delta |
| --- | --- | --- | --- |
| 8 | 131.0n | 66n | **−49.7%** |
| 1024 | 38.88µ | 16.45µ | **−57.7%** |
| 1048576 | 115.8m | 78.6m | **−32.1%** |

More favourable than m5 (−47/−24/−21%), and the reason is in the
control, not in gen: root's own float64 `Median` is
disproportionately slow on this x86 core at small n — identical
code, 37.6 µs vs 10.7 µs on m5 at n=1k (3.5×), while gen's uint32
sort is 15.0 vs 8.5 µs (1.8×) and the machine gap at n ≥ 131k is a
consistent ~1.6× for both arms. The manual arm inherits root's
float64 sort; gen's native uint32 sort does not pay it. Both
machines' columns are reported; neither is cherry-picked.

**float32 pipeline** (floor / manual / gen, ns):

| n | float64 floor | manual f32 | gen f32 | gen vs manual |
| --- | --- | --- | --- | --- |
| 8 | 114 | 112 | 166 | **+48.0%** |
| 1024 | 5,983 | 7,130 | 10,511 | **+47.4%** |
| 1048576 | 6,232,636 | 7,508,120 | 7,298,142 | −2.8% (overlapping ranges — tied) |

The x86 converter makes the multi-step penalty larger than on m5 at
n ≤ 1k. Both arms make two conversion passes — gen converts the
input in for `Mean` and again for `StandardDeviation`; the manual
arm converts in once and fuses the convert-out with the z-score
loop — but gen's two are separate passes each with their own
allocation, and on this machine that costs more than on arm64. At
n=1M the compute dominates and the arms tie. The conclusion above
stands, with a wider margin on this machine.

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

## `l` column (post-fix, `runs/20261229-1523-l`, load 6.5)

Tier-3 families, both fixes in the binary, amd64:

| family, `gen[float64]` vs root | n=8 | n=1024 | n=131072 | n=1048576 |
| --- | --- | --- | --- | --- |
| Entropy | +3.9% | ~ | ~ | ~ |
| Sigmoid | +5.2% | ~ | ~ | −4.1% |
| SoftMax | +3.9% | ~ | ~ | −1.7% |
| Correlation | +3.7% | ~ | ~ | ~ |
| Spearman | n/a | ~ | ~ | ~ |
| AutoCorrelation | +28.8% | ~ | ~ | ~ |
| LinearRegression | +94.1% | **+52.4%** | **+37.8%** | **+71.0%** |

Same shape as m5: every family noise-tied at n ≥ 1k except
LinearRegression, whose two mandatory struct copies cost more on
x86 (+38…+71%) than on arm64 (+15…+46%).

`gen[float32]` vs manual-float32 at n ≥ 1k: Entropy, Sigmoid,
Spearman noise-tied; Correlation +4.4…+8.3% (two float32
conversions against the manual arm's one per direction, on the
x86 converter); LinearRegression +26…+31%. SoftMax and
AutoCorrelation have no manual arm (no manual comparator in the
suite) — their float64 comparison above is the test.

**KendallTau, x86 record** (`runs/20261229-0113-l`, pre-fix binary;
the conversion cost is amortized by the O(n²) kernel): root
61 n / 695 µs / 10.8 s / **690 s** per op at 8 / 1k / 131k / 1M
(twice m5's per-op time — arm64's single core is faster on this
kernel). `gen[float64]`: +93% at n=8 (two copies on a 61 ns op),
~ at 1k, +3.1% at 131k, +3.7% at 1M (±12%). `gen[float32]`: +92%,
~, +2.0%, +9.6% (±12%). The two 1M cells carry ±12% intervals
(one 11.5-minute iteration each, n=10) and are inconclusive on `l`
by the load-audit rule; m5's clean +1.1% decides.

## hp5 column (clean x86, `runs/20261229-2344-hp5` — load 0.00)

Suites 4, 6 and the matrix on the idle Zen 1 box, count=10, all
sizes, KendallTau n=1M opt-out as everywhere. 2 of 163 cells carry a
per-iteration range above 1.10× (`MatrixMean/int32/1024`, 1.11×;
`LinearRegression/float64/1048576`, 1.15× — a 30 ms memory-bound
cell); neither is a close call.

- **H4 extension (Tier 2 `[float64]` vs root)** — 10 cells
  noise-tied, 13 within ±5%, 4 beyond 15%, and the four are all
  `LinearRegression`: **+84.3% / +59.7% / +48.5% / +95.7%** at
  8 / 1k / 131k / 1M. The same struct-copy boundary as on m5
  (+15…+46%) and `l` (+38…+71%), larger on the older core: the two
  mandatory series copies are memory traffic, which Zen 1 pays
  relatively more for than compute. Every other family — Entropy,
  Sigmoid, Correlation, Spearman, KendallTau (≤ 131k) — is tied or
  within ±1.3%.
- **H3′ (Tier 3 `[float32]` vs manual-float32)** — Entropy,
  Sigmoid, Spearman, SoftMax, AutoCorrelation tied or within ±3.2%;
  `LinearRegression` +18…+40% (struct copies, as on m5); and one
  family m5 had tied is **not** tied on x86: `Correlation`
  **+7.5% / +7.5% / +10.8% / +8.1%**. It is a two-argument family
  (data and weights), so it carries the structural gap the phase-3
  two-arg families have (`Covariance` +24%, `WeightedMean` +74% on
  hp5): the manual arm converts once by exploiting the benchmark's
  data==weights aliasing, gen converts both arguments by contract.
  Disclosed; same mechanism, smaller because the Pearson loop itself
  is a larger share of the cell.
- **H4′ (Tier 3 `[float64]` vs root)** — every family tied or
  within ±3% except `LinearRegression` (the same four cells).
- **Case study, uint32 median** — gen vs manual: −48.8% / −37.0% /
  −19.8% at 8 / 1k / 1M (`l`: −49.7 / −57.7 / −32.1).

## Scoreboard additions

| hypothesis | verdict |
| --- | --- |
| H3 (Tier 3) | PASS post-fix (float32 ~ manual except LinearRegression, struct-copy-bound by construction — on all three machines) and except Correlation on x86 (+8…+11%, two-arg structural gap, disclosed) |
| H4 (Tier 3) | PASS post-fix at n ≥ 1k (all families ~ except LinearRegression, disclosed: +15…+46% m5, +38…+71% l, +48…+96% hp5) |

## Follow-ups

- `seriesToF64`/`seriesFromF64` monomorphic dispatch (LinearRegression gap).
- l column for all tables when its run completes.
- Post-fix re-run columns (suite 3 running on m5 at the time of
  writing; suite 4 to follow).
