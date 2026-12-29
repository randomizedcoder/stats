# Scoreboard — all phases

The single table the upstream PR cites; per-phase details and load
disclosures live in the `results-phase*.md` files.

| # | Hypothesis | Verdict |
| --- | --- | --- |
| H1 | Tier 1 `[T]` beats the manual conversion dance | **PASS** — phase 1: −42…−85% per cell, geomean −63.6% (l), all cells significant (m5); stretch ≥2× missed on one cell (`Mode/8/random` 1.44×). Phase 2: suite-2 families −50…−84%, paired geomean −60.4% (l); m5 pending |
| H2 | Tier 1 `[float64]` = root | **PASS** — phase 1: geomean −3.7%/−3.5%, allocations byte-identical. Phase 2: noise-tied except `ChebyshevDistance` +28…+174% (l; kernel shape, fix filed; m5 pending) |
| H3 | Tier 2 `[T]` = manual | **MIXED, pre-fix** — sort-bound tied; scan-class +4…+19% (root-caused: shape-stencil conversion; monomorphic fix implemented, re-run pending); two-arg families structurally slower (aliasing, disclosed) |
| H4 | Tier 2 `[float64]` ≤ root + 15% at n=1k | **FAILED pre-lever** — scan-class +44…+466% (copies dominate); pre-registered float64 fast-path lever pulled; post-fix re-run pending |
| H5 | Tier 1 allocations | **PASS** — scans 0/2400 typed rows; sort-bound = root's exact profile (criterion amended, decisions log) |
| H6 | No generics stencil/dictionary tax | **PASS on m5** (±0.2%); l inconclusive (interference, disclosed) |
| H7 | Half-width data halves the bytes at n=1M | **CONFIRMED on m5** (Median −20%/−23%, 4 MiB vs 8 MiB); l sorted −70.9%, random noise-tied |

Pending: m5 phase-2/3 column; post-fix suite-3 re-run (both
machines); phase-4 (Tier 3, suite 4 + case study + matrix).
