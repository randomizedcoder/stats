# Scoreboard — all phases

The single table the upstream PR cites; per-phase details and load
disclosures live in the `results-phase*.md` files.

| # | Hypothesis | Verdict |
| --- | --- | --- |
| H1 | Tier 1 `[T]` beats the manual conversion dance | **PASS** — phase 1: −42…−85% per cell, geomean −63.6% (l), all cells significant (m5); stretch ≥2× missed on one cell (`Mode/8/random` 1.44×). Phase 2: suite-2 families −50…−84%, paired geomean −60.4% (l); −58…−86% on every cell on clean hp5, −3…−77% on m5 |
| H2 | Tier 1 `[float64]` = root | **PASS** — phase 1: geomean −3.7%/−3.5%, allocations byte-identical. Phase 2: ChebyshevDistance breached (+28…+174% l, +34/+147% m5 — wraparound-safe conditional vs `math.Abs`); **fixed and verified** (widened float loop, post-fix noise-tied at every size; +2.0%/+1.2% at 131k/1M on clean hp5). Clean x86 column (hp5): 106 of 111 suite-1/2 cells tied or within ±15%, allocations byte-identical on three machines |
| H3 | Tier 2 `[T]` = manual | **PASS post-fix on three machines** — single-input families tied (clean l run `1439`: Mean within 4.7%, everything else noise-tied; clean hp5: Mean +1.3%, Variance +0.5%, sort-bound tied; the x86 pre-fix scan gap was root-caused to shape-stencil codegen and fixed); two-arg families structurally slower (manual exploits data==weights aliasing; disclosed, not a regression); n=8 pays ~1 ns fast-path dispatch (disclosed) |
| H4 | Tier 2 `[float64]` ≤ root + 15% at n=1k | **FAILED pre-lever, PASSES post-lever on both machines** — pre: scan-class +44…+466% (copies dominate; breach on the record, incl. l Mean/1k +158%). Post: l (clean run) every n ≥ 1k cell within ±1.5%, hp5 within ±0.9%, m5 noise-tied; n=8 pays the dispatch (~1 ns on m5, ~2.6 ns on Zen 3, ~6 ns on Zen 1; disclosed) |
| H5 | Tier 1 allocations | **PASS** — scans 0/2400 typed rows; sort-bound = root's exact profile (criterion amended, decisions log) |
| H6 | No generics stencil/dictionary tax | **PASS on m5** (±0.2%) **and on hp5** (clean x86: +0.05%/−1.35%); l inconclusive (interference, disclosed). Matrix: Mean within ±2.5% across all twelve predeclared types |
| H7 | Half-width data halves the bytes at n=1M | **CONFIRMED on m5** (Median −20%/−23%) **and hp5** (−19%/−59%), 4 MiB vs 8 MiB; l sorted −70.9%, random noise-tied |
| H3′ | Tier 3 `[float32]` = manual | **PASS post-fix on three machines** — every family ~ except LinearRegression (struct-copy-bound by construction, disclosed) and Correlation on x86 (hp5 +8…+11%, the two-argument structural gap, disclosed) |
| H4′ | Tier 3 `[float64]` = root | **PASS post-fix on three machines at n ≥ 1k** — every family ~ or within ±3% except LinearRegression (+15…+96% across the machines, the two mandatory series copies; grows with the core's memory cost, disclosed) |

Nothing is pending. The x86 column comes entirely from the one
idle machine from phase 1 to the matrix (`1940-hp5`, `2259-hp5`,
`2344-hp5`); the `l` phase-3/4 columns (clean, load 4.3–6.5, qemu
VM present) stand as corroboration and agree with it on every
verdict. One x86-only deviation surfaced on hp5 and is disclosed
above: `Correlation` in float32 (+8…+11%, two-argument structural
gap).

**Load disclosure (corrected 2026-12-29):** the `l` runs for phases
1–3 were not idle — they started at load 14.9 and 35.9 (24 threads).
`docs/bench/load-audit.md` measures the effect with a same-code
control across runs and relabels the affected cells; the clean
post-fix runs (`1439-l`, load 4.3) carry the l column from here.
**hp5 (Zen 1, load 0.08) is the clean x86 column from 2026-12-29
19:40**: 0 of 691 suite-1–3 cells carry a per-iteration range above
1.10×, and it settles the nine cells the audit left inconclusive.
