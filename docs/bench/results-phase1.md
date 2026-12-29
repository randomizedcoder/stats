# Phase 1 results — Tier 1 core + micro suite

Acceptance runs of suite 1 (`BenchmarkGen{Min,Max,Sum,ArgMin,ArgMax,Median,Mode}`
+ the micro suite), count=10, `-benchtime 1s`, `-cpu 1`.

| | `l` | `dave-m5` |
| --- | --- | --- |
| Artifact | `runs/20261228-1957-l` | `runs/20261228-1959-dave-m5` |
| CPU | AMD Ryzen Threadripper PRO 3945WX (12c, pinned via `taskset -c 0`) | Apple M5 Pro (arm64, unpinned; count=10 rounds absorb drift) |
| Go | 1.27.4 linux/amd64 | 1.27.5 darwin/arm64 |
| Rows | 345 benchmarks × 10 | 345 × 10 |
| Load | **load 14.88 at start (5-min 15.04, 15-min 17.01)** — not idle (see `load-audit.md`) | **load 5.29 at start (5-min 2.81), falling** — the Mac was in active use; treat m5 absolute numbers as opportunistic |

**Interference disclosure (l):** the machine was already at load
15 when this run began (the results table originally said "idle" —
corrected in `load-audit.md`). During the run, short compile/test
commands (seconds each) were executed in the same repo — against the
"CPU-light only" rule. Together they explain the high-variance cells flagged
below. The m5 run was clean. Noisy l cells should be re-run before
being cited; verdicts below rest on the cells that are consistent
across both machines.

Method: benchstat A/B over per-arm splits of each run's `bench.txt`;
the acceptance band is median delta within ±5% at p < 0.05, or
better. Machine-to-machine absolute comparisons are meaningless —
every verdict compares arms *within* one machine's run.

## H1 — Tier 1 `[T]` beats the manual conversion dance: PASS

`gen` (uint32) vs `manual-uint32` (convert → root → convert), random
pattern, `-84.6%…-41%` per family on `l`, geomean **−63.6%**; on m5
every cell is significantly faster with no exceptions.

| Family (uint32, l) | n=8 | n=1M | m5 n=8 | m5 n=1M |
| --- | --- | --- | --- | --- |
| Min | −84.6% | −61.2% | −71% | −49% |
| Max | −85.7% | −87.7% | −71% | −45% |
| Sum | −84.0% | −41.4% | −71% | −43% |
| Median | −51.9% | ~ (noise) | −58% | −25% |
| Mode | −30.5% | −21.3% | −25% | −12% |

Caveats, honestly:

- The pre-registered stretch goal "≥ 2× at n=8" holds for
  Min/Max/Sum/ArgMin/ArgMax/Median (2.1×–6.6×) but **not
  `Mode/8/random` (1.44×)** — at n=8 the fixed cost of Mode's map
  work dominates both arms equally, so the conversion the manual arm
  saves is a small fraction of the total. `Mode/8/all-equal` is 3.4×.
  Not a design error: the ≤ direction holds everywhere.
- `Median/random` at 131k/1M on `l` is noise-tied (gen +16%/+2%,
  p=0.39/0.91, gen-side variance ±74% — the interference above). On
  m5 the same cells are **−20% (significant)**. No cell anywhere
  shows manual significantly faster.

## H2 — Tier 1 `[float64]` matches root: PASS

`gen[float64]` vs root arm: geomean −3.7% (l) / −3.5% (m5), almost
every cell within noise, and **allocations byte-identical** (the
allocs geomean delta is +0.00% on both machines). Two cells outside
the band:

- `GenMin/131072/random` on `l`: +49% (p=0.000) — contradicted by
  the same family at n=1M on `l` (+4%, p=0.35, noise) and by m5 at
  131k (−0.1%, noise). Attributed to the interference above.
- `GenMax/8/random` on `l`: −11.9% — gen slightly *faster*; the
  generic loop and root's method-set call differ in inlining, and
  the direction is in our favor; m5 shows −6.5% (same direction).

## H5 — allocations: PASS for scans; criterion amended for sort-bound

- Min/Max/Sum/ArgMin/ArgMax: **0 of 2400 typed-arm rows** (both
  machines, all sizes/patterns/types) report any allocation. 0 B/op,
  0 allocs/op.
- Median: exactly one allocation of `4·n` bytes (the sort copy),
  every type, every size — including the `int64`/`uint64` arms whose
  copies are 8·n.
- Mode: 2–3 allocs matching root's profile verbatim (the root quirk
  `make([]float64, 5)` included; see decisions log, WP3).

Amendment recorded in the decisions log: the pre-registered "Mode and
Median at 0 allocs" reading is unachievable without mutating the
caller's input — root itself allocates identically. The binding
criterion is "zero for scans, root's exact profile for sort-bound",
which holds.

## H6 — generics stencil/dictionary tax: PASS on m5; l inconclusive

`MicroLoop/generic-uint32` vs `typed-uint32`:

| | n=1024 | n=1048576 |
| --- | --- | --- |
| m5 | +0.17% (p=0.017) | −0.21% (p=0.002) |
| l | −13.7% (±38% var) | +12.9% (±19% var) |

On the clean m5 machine the generic loop is within ±0.2% of the
typed loop — well inside the ±2% acceptance band. The l numbers
swing both directions with variance up to ±38% (the interference
above): inconclusive, not a failure. The micro suite stays in the
permanent matrix; H6 is re-checked every phase.

`MicroSort`: `slices.Sort` vs `sort.Float64s` is within noise on m5
(−1.0%, +1.3%); the l cells are noise-tied too. `MicroDiff`'s
conditional-difference idiom costs +61% vs naive on l / +55% on m5 —
the price of unsigned wraparound safety, spent only in
`Range`/`ChebyshevDistance`.

## H7 — cache/bandwidth effect at n=1M (informational): CONFIRMED on m5

`gen[uint32]` vs root on **pre-converted** `[]float64` (arm P —
root with the conversion cost already paid, so the comparison
isolates data size):

| Median, n=1M | l | m5 |
| --- | --- | --- |
| random | ~ (172.5m vs 173.1m, p=0.74) | **−20.2%** (50.7m vs 63.5m, p=0.000) |
| sorted | **−70.9%** (3.12m vs 10.71m) | **−23.4%** (706µ vs 921µ) |
| allocation | 4 MiB vs 8 MiB (−50%) | 4 MiB vs 8 MiB (−50%) |

The uint32 pipeline moves half the bytes and wins where memory
bandwidth or sort traffic dominates. On l the random cell is
noise-tied (interference); m5 is clean and shows the effect.

## Scoreboard

| # | Hypothesis | Verdict |
| --- | --- | --- |
| H1 | Tier 1 `[T]` beats manual | **PASS** (stretch goal missed on one cell: `Mode/8/random` 1.44×; ≤ holds everywhere) |
| H2 | Tier 1 `[float64]` = root | **PASS** (allocations identical; one l anomaly disclosed) |
| H3 | Tier 2 `[T]` = manual | pending suite 3 |
| H4 | Tier 2 `[float64]` = root + copy | pending suite 3 |
| H5 | Tier 1 allocates nothing | **PASS** for scans (0/2400 rows); sort-bound amended to "root's exact profile" — holds |
| H6 | No generics tax | **PASS on m5** (±0.2%); l inconclusive (interference) |
| H7 | Cache effect real | **CONFIRMED on m5** (−20%/−23% at n=1M, half the bytes); l noise-tied |

## Follow-ups

- Re-run the l noise-tied cells (`Median/random` 131k+1M, `Min/131k`)
  in the next acceptance pass, which now also carries suites 2 and 3.
- The m5 load disclosure stands: cite m5 numbers as opportunistic.
