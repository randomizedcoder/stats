# Phase 3 results — Tier 2 delegation (suite 3)

Acceptance run of suite 3 (`BenchmarkGen{Mean,Variance,StandardDeviation,
Covariance,WeightedMean,PercentileT2,Quartile,InterQuartileRange,
Midhinge,Trimean,MedianAbsoluteDeviation}`), count=10, `-benchtime 1s`,
`-cpu 1`. Arms: `{float64, uint32, int64}` + `root` + `manual-uint32`
(reduced matrix; sort-bound families drop n=8).

| | `l` | `dave-m5` |
| --- | --- | --- |
| Artifact | `runs/20261228-2204-l` | `runs/20261228-2246-dave-m5` |
| Load | **load 35.90 at start (5-min 36.94)** — heavily loaded (1.5× threads); see `load-audit.md`. The post-fix suite-3 re-run `runs/20261229-1439-l` (load 4.31) is the clean l column and supersedes this run for suite 3 | load 2.62 at start, falling |

**Status of the float64 fast path:** the `l` and in-flight m5 runs
predate the lever (below). Phase-3 H4 numbers therefore describe the
*original* converters; the post-lever re-run section records what
changed.

## H3 — Tier 2 `[T]` within noise of the manual dance: MIXED on `l`

`gen[uint32]` vs `manual-uint32` (convert → root → convert), `l`:

- **Sort-bound families — TIED.** Percentile, Quartile, IQR,
  Midhinge, Trimean, MAD: all cells noise-tied or within ±2.5%,
  several cells significantly *faster* for gen (IQR −7.8%/−13.4%).
  The conversion is fully amortized by the O(n log n) sort, as
  designed.
- Scan-class delegations — +4% to +19% for gen (cause found and
  fixed). Mean (+6…+19%), Variance (+2…+7%), StandardDeviation
  (+3…+9%): every cell p<0.05, ~0.2–0.3 ns/element constant across
  sizes. Disassembly of the acceptance binary (`go tool objdump` on
  the run's `gen.test`) found it: generic code is compiled per GC
  *shape*, so `float64(v)` in the `[T]` loop is a per-element sign
  test plus halve-convert-double shared across the 64-bit shape —
  monomorphic manual code pays none of it. **Fix implemented**
  (design-generics §3.6): `toF64`/`fromF64` dispatch once per call
  to monomorphic per-type loops; named types keep the generic loop.
  Numbers below were taken pre-fix; the re-run section updates them.
- **Two-argument families — structurally slower, by contract.**
  Covariance (+17…+33%) and WeightedMean (+65…+90%): the manual arm
  exploits the benchmark's data==weights setup to convert *once* and
  pass the same slice to both parameters; `gen.Covariance(x, y)`
  cannot know the arguments alias and converts both. These cells
  measure the aliasing hand-write can exploit and the generic
  contract cannot, not kernel efficiency. Recorded here so the
  numbers are not misread as a regression.

## H4 — Tier 2 `[float64]` ≤ root + 15% at n=1k: **FAILED — lever pulled**

Gate cells (gen[float64] vs root, `l`, n=1024, random):

| family | delta at n=1024 | delta range, all sizes |
| --- | --- | --- |
| Mean | **+158%** | +111…+403% |
| WeightedMean | **+307%** | +218…+466% |
| Variance | +58% | +48…+81% |
| StandardDeviation | +49% | +43…+80% |
| Covariance | +44% | +39…+115% |
| PercentileT2 | +3.8% | ~ to +3.8% |
| Quartile, IQR, Midhinge, Trimean, MAD | ~ | ~ to +5.8% |

Scan-class delegations breach the gate at every size: the two
conversion copies dominate the kernel (root's Mean at n=1k is
738 ns; two copies add ~500 ns). Sort-bound families pass — the
sort amortizes the copies, exactly as the design predicted for
H3's manual comparison.

**The pre-registered response (design-benchmarks §8, lever):**
`toF64`/`fromF64` now take the float64 fast path — when `T` is
`float64` exactly, the slice passes through with no copy (named
float types still convert; `[]celsius` is not `[]float64`).
Design-generics §3.6 amended accordingly. Expected effect: Tier 2/3
`gen[float64]` drops to noise vs root, and the delegation's
allocation profile becomes byte-identical to root by construction.

**Post-lever verification:** pinned by `TestFastPathIdentity` and
`TestFastPathZeroAlloc` (aliasing + zero-alloc Mean); the affected
suite-3 float64 cells re-run in the next acceptance pass on both
machines, and the numbers land here when they do. The gate verdict
above describes the pre-lever state and stays on the record.

## Post-fix re-run (m5, `runs/20261229-0759-dave-m5`)

Suite 3 alone, both fixes in the binary:

- **H4 now PASSES.** `gen[float64]` vs root: every cell at
  n ≥ 1024 is noise-tied or within ±1.5% — Mean +0.46%, Covariance
  +0.05%, WeightedMean +0.27%, Variance/StdDev ~. The n=8 cells pay
  the fast-path detection (type switch + interface conversion,
  ~1 ns fixed): +6…+44%, visible only where the call itself is
  nanoseconds. The gate is defined at n=1k; it passes with room to
  spare, and the small-n dispatch cost is disclosed here.
- **H3 single-input scans: tied** (Mean/Variance/StdDev ~ at
  n ≥ 1024; n=8 +4…+12% dispatch as above). arm64 was already tied
  pre-fix — the shape-stencil tax was x86-specific — so this
  re-run confirms the monomorphic loops did not regress arm64.
- Covariance/WeightedMean keep the structural aliasing gap
  (+6…+83%, disclosed above) — unchanged by the fixes, as expected.

`l`'s post-fix column is below.

## Post-fix re-run (`l`, `runs/20261229-1439-l`, clean — load 4.3)

Suite 3 alone on the machine that produced the pre-lever breach,
both fixes in the binary, background load only. This run
supersedes `2204-l` for suite 3 (that run started at load 36 —
see `load-audit.md`).

**H4 PASSES on `l`.** `gen[float64]` vs root:

| family | n=8 | n=1024 | n=131072 | n=1048576 |
| --- | --- | --- | --- | --- |
| Mean | +37.4% | +0.9% | ~ | ~ |
| Variance | +6.6% | ~ | ~ | ~ |
| StandardDeviation | +6.3% | ~ | ~ | ~ |
| Covariance | +20.1% | +0.2% | ~ | ~ |
| WeightedMean | +40.0% | ~ | ~ | ~ |
| PercentileT2, Quartile, InterQuartileRange, Midhinge, Trimean, MedianAbsoluteDeviation | n/a (sort-bound drop n=8) | ~ (Midhinge +1.5%) | ~ | ~ |
| geomean (all cells) | | | | **+2.7%** |

Pre-lever on this machine Mean/1k was +158% and WeightedMean/1k
+307%; they are now +0.9% and tied. Every n ≥ 1k cell is within
±1.5%; intervals are ±0–4% throughout. The n=8 column is the
~1 ns fast-path dispatch, as on m5.

**H3: single-input families tied.** `gen[uint32]` vs
manual-uint32: Variance, StandardDeviation and every sort-bound
family noise-tied at all sizes (sort-bound geomean within 3.3%);
Mean +2.1% / +4.7% / ~ at 1k / 131k / 1M (+8.5% at n=8). The
pre-fix x86 scan gap (+4…+19%) is gone — the monomorphic loops
closed it on the machine that had it.

The two-arg families keep their structural gap, unchanged by the
fixes as expected: Covariance +15.7% / +14.7% / +18.9%,
WeightedMean +63.2% / +71.9% / +86.3% at 1k / 131k / 1M (the
manual arm converts once by exploiting the benchmark's
data==weights aliasing; `gen` converts both arguments by contract —
disclosed above, not a regression).

## Post-fix re-run on the clean x86 column (hp5, `runs/20261229-2259-hp5` — load 0.08)

Suite 3 on the idle Zen 1 box (0 of 186 cells with a per-iteration
range above 1.10×; governor `performance`). This is the x86 column
the load audit asked for; it agrees with `1439-l` and m5.

**H4 PASSES on hp5.** `gen[float64]` vs root: of 38 cells, 27 are
noise-tied and 11 significant — every n ≥ 1024 cell within ±0.9%
(Mean +0.6% / +0.3% at 1k/1M, Variance ~, Covariance ~,
WeightedMean +0.9% at 1k, the sort-bound families −0.3…+0.8%);
geomean +3.1%, all of it the n=8 column. At n=8 the fast-path
dispatch costs ~6 ns per call on Zen 1: Mean +64.8% (9.6 → 15.9 ns),
WeightedMean +48.5%, Covariance +13.7%, StandardDeviation +5.8%,
Variance +3.6% — the same lever price as on `l` (~2.6 ns) and m5
(~1 ns), scaled by the core.

**H3: single-input families tied.** `gen[uint32]` vs
manual-uint32 at n=1024: Mean +1.3%, Variance +0.5%,
StandardDeviation +0.5%, and every sort-bound family
(PercentileT2, Quartile, InterQuartileRange, Midhinge, Trimean,
MedianAbsoluteDeviation) noise-tied. The two-arg families keep
their disclosed structural gap: Covariance +24.1% / +24.5% / +26.6%,
WeightedMean +73.6% / +84.1% / +74.5% at 1k / 131k / 1M — between
the `l` (+16…+19% / +63…+86%) and m5 figures, same mechanism.

## Scoreboard

| hypothesis | verdict |
| --- | --- |
| H3 | **PASS post-fix for single-input families on three machines** (sort-bound tied pre- and post-fix; scans tied post-fix on m5, clean `l` and hp5; n=8 pays the dispatch — ~1 ns on m5, ~2.6 ns on Zen 3, ~6 ns on Zen 1 — disclosed; two-arg families structurally slower — aliasing, disclosed, not a regression) |
| H4 | **FAILED pre-lever, PASSES post-lever on three machines** (pre-lever breach on the record above: l Mean/1k +158%; post-lever l every n ≥ 1k cell within ±1.5%, hp5 within ±0.9%, m5 noise-tied; n=8 pays the dispatch, disclosed) |

## Follow-ups

- ~~Disassemble `toF64[uint32]`-in-`Mean` vs the manual closure~~
  **done** (results above): shape-stenciled conversion carried the
  per-element dispatch; monomorphic loops implemented.
- Re-run suite-3 cells post-fix on both machines — **done** (m5
  `0759`, l `1439`; both sections above).
- m5 column for every table above — recorded in
  `runs/20261228-2246-dave-m5` (load 2.62 falling).
