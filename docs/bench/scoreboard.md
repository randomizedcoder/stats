# Scoreboard — all phases

The single table the upstream PR cites; per-phase details and load
disclosures live in the `results-phase*.md` files.

| # | Hypothesis | Verdict |
| --- | --- | --- |
| H1 | Tier 1 `[T]` beats the manual conversion dance | **PASS** — phase 1: −42…−85% per cell, geomean −63.6% (l), all cells significant (m5); stretch ≥2× missed on one cell (`Mode/8/random` 1.44×). Phase 2: suite-2 families −50…−84%, paired geomean −60.4% (l); m5 pending |
| H2 | Tier 1 `[float64]` = root | **PASS** — phase 1: geomean −3.7%/−3.5%, allocations byte-identical. Phase 2: ChebyshevDistance breached (+28…+174% l, +34/+147% m5 — wraparound-safe conditional vs `math.Abs`); **fixed and verified** (widened float loop, post-fix noise-tied at every size) |
| H3 | Tier 2 `[T]` = manual | **PASS post-fix on both machines** — single-input families tied (l clean run `1439`: Mean within 4.7%, everything else noise-tied; the x86 pre-fix scan gap was root-caused to shape-stencil codegen and fixed); two-arg families structurally slower (manual exploits data==weights aliasing; disclosed, not a regression); n=8 pays ~1 ns fast-path dispatch (disclosed) |
| H4 | Tier 2 `[float64]` ≤ root + 15% at n=1k | **FAILED pre-lever, PASSES post-lever on both machines** — pre: scan-class +44…+466% (copies dominate; breach on the record, incl. l Mean/1k +158%). Post: l (clean run) every n ≥ 1k cell within ±1.5%, m5 noise-tied; n=8 pays ~1 ns dispatch (disclosed) |
| H5 | Tier 1 allocations | **PASS** — scans 0/2400 typed rows; sort-bound = root's exact profile (criterion amended, decisions log) |
| H6 | No generics stencil/dictionary tax | **PASS on m5** (±0.2%); l inconclusive (interference, disclosed). Matrix: Mean within ±2.5% across all twelve predeclared types |
| H7 | Half-width data halves the bytes at n=1M | **CONFIRMED on m5** (Median −20%/−23%, 4 MiB vs 8 MiB); l sorted −70.9%, random noise-tied |
| H3′ | Tier 3 `[float32]` = manual | **PASS post-fix on m5** — every family ~ except LinearRegression (struct-copy-bound by construction, disclosed); l pending |
| H4′ | Tier 3 `[float64]` = root | **PASS post-fix on m5 at n ≥ 1k** — every family ~ or ≤ ±0.5% except LinearRegression (+44%, the two mandatory series copies, disclosed) |

Pending: `l`'s phase-4 run (KendallTau n=1M cells are ~40
min/iteration on the pinned core — ETA this evening) and l's
post-fix columns (suite 3, suite 4, case study, matrix), which
run as one scoped `bench-gen-pat` pass when the machine frees.

**Load disclosure (corrected 2026-12-29):** the `l` runs for phases
1–3 were not idle — they started at load 14.9 and 35.9 (24 threads).
`docs/bench/load-audit.md` measures the effect with a same-code
control across runs and relabels the affected cells; the clean
post-fix runs (`1439-l`, load 4.3) carry the l column from here.
