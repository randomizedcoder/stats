# Load audit — the `l` column

Written 2026-12-29 after noticing that the results docs labelled
every `l` run "idle" while each run's own `environment.txt` recorded
otherwise. This file is the correction and the measured consequence.
Going forward the rule is: **the run's `environment.txt` is the only
authority on load — docs quote it verbatim, never a recollection.**

## What was recorded vs what the docs claimed

`l` is a 12-core / 24-thread Threadripper PRO 3945WX; the benchmark
binary is pinned to core 0 via `taskset -c 0`. A background qemu VM
(`vagrant_victim`, ~1.3 cores on cores 17–21) has been running since
2026-12-28 11:28 — it was up for every run below. Load is the
1/5/15-minute average at the moment the run started.

| Run | Load at start (1/5/15 min) | Docs said | Corrected |
| --- | --- | --- | --- |
| `20261228-1957-l` (phase 1) | 14.88 / 15.04 / 17.01 | idle | **loaded** — ~0.6× threads; phase 1's interference note covered only the short compile/test commands, not this |
| `20261228-2204-l` (phases 2, 3) | 35.90 / 36.94 / 37.27 | idle | **heavily loaded** — 1.5× threads, sustained for the preceding 15 minutes |
| `20261229-0113-l` (phase 4) | 6.04 / 5.97 / 6.67 | idle | background VM only |
| `20261229-1439-l` (suite 3, post-fix) | 4.31 / 4.65 / 5.04 | — | background VM only |
| `20261229-1523-l` (Tier 3, post-fix) | 6.46 / 6.20 / 5.68 | — | background VM only; its matrix phase caught a burst (see `results-matrix.md`) |
| `20261229-1626-l` (suites 1+2, clean re-run) | 9.79 / 11.49 / 12.93 | — | **contaminated** — other sessions' builds ran on the machine from ~17:05 (load 20–35); 253 of 505 cells show a per-iteration max/min above 1.10 |

m5 runs recorded 1.7–5.3 throughout and were disclosed at the time.
| `20261229-1940-hp5` (suites 1–3, the clean x86 column) | 0.08 / 0.02 / 0.06 | idle | **idle** — 0 of 691 cells range > 1.10× (worst 1.07×); governor `performance`; the run itself reads load 1.00 |
| `20261229-1855-hp5`, `…-dave-m5` (dev tier) | 0.08 / 0.02 / 0.06 (hp5); 1.9 (m5) | — | clean; dev tier only (`tier: dev`) |

## Measured effect — a control across two runs

The `root` arm is byte-identical code in `2204-l` (load 36) and
`1439-l` (load 4.3), so comparing it across the two runs measures
what the load did, free of any gen-side change. Over the 111 suite-3
`root` cells:

| | cells |
| --- | --- |
| noise-tied | 93 |
| moved ≤ 5% | 16 |
| moved > 5% | 2 |

The two that moved are the longest cells: `PercentileT2/131072`
(13.17 ms ± 9% → 11.16 ms ± 1%, −15.3%) and `PercentileT2/1048576`
(120.9 ms ± 18% → 102.5 ms ± 2%, −15.3%). That is the load's
signature: inflated absolute time and a wide confidence interval on
cells that run long enough to meet the interference.

Inside the `2204-l` run, the cells whose confidence interval is
≥ ±10 % in either arm (benchstat, n=10) are therefore
**inconclusive on `l`**, whatever their p-value:

| Cell | CI (root / gen[float64]) | Reported | Status |
| --- | --- | --- | --- |
| `Min/131072` | ±16 % / ±31 % | ~ | inconclusive on l |
| `Max/131072` | ±2 % / ±22 % | ~ | inconclusive on l |
| `Median/8/sorted` | ±9 % / ±56 % | −38 % | inconclusive on l |
| `Median/131072/random` | ±14 % / ±6 % | +12 % | inconclusive on l |
| `Quartile/1024` | ±25 % / ±10 % | ~ | inconclusive on l |
| `Product/1048576` | ±9 % / ±15 % | ~ | inconclusive on l |
| `ChebyshevDistance/131072` | ±15 % / ±11 % | +174 % | **stands** — the effect is 15× the interval; m5 clean shows +147 % |
| `ChebyshevDistance/1048576` | ±40 % / ±1 % | +163 % | **stands** — same |
| `Mean/8` (H4, pre-lever) | ±7 % / ±37 % | +403 % | **stands** — root cause found in disassembly and fixed |

Every other `2204-l` cell had intervals under ±10 % and its
within-run comparison stands as reported.

## Consequence for the verdicts

- No verdict flips. Every inconclusive cell was reported as a tie
  or a small delta, and in each case m5's clean run is the deciding
  column (H2's Min/Max/Median ties hold there at ±0.2 %). The
  effects that were large (ChebyshevDistance, the H4 breach) exceed
  their intervals by an order of magnitude and were independently
  root-caused.
- What changes is the **strength** of the `l` column: for the nine
  cells above it is "not determined", not "tied".
- The suite-1/2 `l` column (phases 1 and 2) rests on the two loaded
  runs only. A clean re-run on `l` (`runs/20261229-1626-l`) was
  attempted and **is itself contaminated**: builds from other
  sessions on the machine pushed the load to 20–35 for most of its
  second half, and half its cells carry the burst signature
  (`ChebyshevDistance`, `Range`, `Winsorize`, the `Moving*`
  families: every cell; `Mode` 40 of 64). It is kept as a rough
  cross-check only and feeds no verdict.
- `l` is a shared machine; its load cannot be controlled from here.
  The clean x86 column therefore moves to an idle x86 box —
  **hp5** (Ryzen 5 PRO 2400G, Zen 1, load 0.00), added as a fourth
  environment (`nix run .#sync-hp5`, `bench-hp5`). Its runs are
  labelled `hp5` throughout; the `l` column stays what it was,
  disclosed.
- **Resolution (hp5, `runs/20261229-1940-hp5`):** the clean x86
  column exists and settles the nine inconclusive cells — all ties
  or within the ±5% band except `Median/8/sorted` (−10.4%, in gen's
  favour) and `Mean/8` (+64.9%, the fast-path dispatch cost, ~6 ns
  on Zen 1). The table is in `results-phase1.md` ("Clean x86
  column"). H6, which `l` could not decide, passes there
  (+0.05% / −1.35%). Suites 4–6 and the matrix run on hp5
  overnight; until they land, the phase-3/4 x86 columns are the
  clean `l` runs (`1439-l`, `1523-l`, `1609-l`, load 4.3–6.5, VM
  present), which stand as disclosed.

## Rule adopted

1. Quote `environment.txt` load verbatim in every results table.
2. Flag any cell with a benchstat interval ≥ ±5 % as
   inconclusive-on-this-machine regardless of p-value; the cleanest
   machine decides.
3. A run that starts above ~0.5× thread count is disclosed as
   loaded, and its long cells (≥ 10 ms/op) are suspect by default.
   The thread count is the machine's: the load average is for the
   whole machine, and a session restricted by affinity (`nproc`
   reports 2 of hp5's 8) would otherwise see its own single-threaded
   benchmark — 1.0 on the average — fill half of a two-CPU threshold.
   The A/B harness (`nix run .#perf-ab`) applies this rule
   automatically and records both CPU counts.
4. A base-versus-head comparison runs with the same test files on
   both sides and in at least two code layouts (`BENCH_LAYOUTS`,
   default 2). A tight kernel's time depends on where the linker
   places it: on hp5 the moving-extrema deque, unchanged, measures
   1.7 ms in one test binary and 2.7 ms in another. A cell whose
   head/base ratio moves by more than ten percentage points between
   layouts is disclosed as layout-sensitive and quoted as a range
   (found 2026-12-30; `review-moving-extrema.md`, "Code layout").
5. Every base-versus-head run keeps the cells whose code is the
   same on both sides as controls. Their spread between layouts is
   the run's noise floor for cross-binary differences on that
   machine, and a gain smaller than it is inconclusive there until
   a same-binary kernel comparison or a second machine supports it.
   Found 2026-12-31 (`results-perf.md`, P3): the unchanged integer
   scan cells of the moving extrema moved up to 17 points between
   layouts on hp5 while their base figures held to three digits, so
   the integer gain of 11–12% at the crossover rests on the
   same-binary probe and on dave-m5, not on the A/B alone.
