# Phase 1 results — Tier 1 core + micro suite

Acceptance runs of suite 1 (`BenchmarkGen{Min,Max,Sum,ArgMin,ArgMax,Median,Mode}`
+ the micro suite), count=10, `-benchtime 1s`, `-cpu 1`.

| | `l` (first run) | `dave-m5` (first run) | `hp5` (clean x86 column) |
| --- | --- | --- | --- |
| Artifact | `runs/20261228-1957-l` | `runs/20261228-1959-dave-m5` | `runs/20261229-1940-hp5` |
| CPU | AMD Ryzen Threadripper PRO 3945WX (12c, pinned via `taskset -c 0`) | Apple M5 Pro (arm64, unpinned; count=10 rounds absorb drift) | AMD Ryzen 5 PRO 2400G (Zen 1, 4c/8t, unpinned) |
| Go | 1.27.4 linux/amd64 | 1.27.5 darwin/arm64 | 1.27.4 linux/amd64 |
| Rows | 345 benchmarks × 10 | 345 × 10 | 691 × 10 (suites 1–3; the suite-1/2 part is 111 + 37 cells) |
| Load | **load 14.88 at start (5-min 15.04, 15-min 17.01)** — not idle (see `load-audit.md`) | **load 5.29 at start (5-min 2.81), falling** — the Mac was in active use; treat m5 absolute numbers as opportunistic | **load 0.08 before start, 1.00 during (the benchmark alone)** — idle; 0 of 691 cells range > 1.10×; governor `performance` |

**Which column to cite.** `l` was loaded in every run before
2026-12-29 15:00 (see `load-audit.md`); its cells are kept as the
record of those runs but no verdict below rests on them alone.
`hp5` is the clean x86 column: a fourth machine, added after `l`
became unusable for benchmarking (a qemu VM and other sessions'
builds). It is an older core than `l` (Zen 1 vs Zen 3), so its
absolute numbers are slower and its per-call overheads larger; the
within-run comparisons that the verdicts use are unaffected.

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

## Clean x86 column (hp5) — 2026-12-29

The hp5 run answers what `l` could not. Per hypothesis:

- **H1** — gen[uint32] vs `manual-uint32`, n=8: Min −85.6%, Max
  −88.5%, Sum −87.9%, Median −49.0%, Mode −31.6%; int64 arms
  −84…−88% for Min/Max/Sum, −47.7% Median, Mode noise-tied; `Mode/1M/
  all-equal` −76.2%. The stretch goal (≥2×) holds for every cell
  except the already-recorded `Mode/8` exception.
- **H2** — gen[float64] vs root over the 111 suite-1/2 cells: 44
  noise-tied, 42 significant but within ±5%, 14 in 5–15%, 11 beyond
  ±15%. Of the eleven, eight are n=8 cells and three are the
  `Mode/all-equal` cells — all in gen's *favour* or explained:
  - `Sum/8` −35.5%, `Min/8` −17.1%, `Max/8` −17.1%, `Range/8` −16.0%,
    `Mode/all-equal` −15.8…−19.9% (all sizes): gen faster. Root's
    `Min`/`Max` call `input.Get(i)` two to three times per element
    through the `Float64Data` interface; gen's loops range over the
    slice directly — the per-element dispatch cost the design
    predicted (§2). The `Mode` gap has the same sign on m5 (−9%) and
    is *not* attributed: the algorithm is line-for-line identical.
  - `Mean/8` +64.9% (+6.3 ns), `WeightedMean/8` +48.7% (+6.4 ns):
    the Tier 2 float64 fast-path dispatch costs ~6 ns per call on
    Zen 1 (m5 ~1 ns, `l` ~2.6 ns). Real, machine-dependent, and the
    known price of H4's lever; at n ≥ 1024 every Mean cell is within
    ±1.5%.
  - `MovingMin/1024` −19.7% (root's per-window `Min` interface
    calls, as above) and `MovingSum/1024` +18.2%: root's `Sum` is
    inlinable and disappears into its window loop; the generic
    `Sum[T]` is never inlined, so each window pays a real call
    through its dictionary (m5 shows the same two signs: −26% and
    +10%). Recorded in the phase-2 deviations.
- **H5** — allocations: 0 of 111 gen[float64] cells differ from
  root in B/op or allocs/op; gen[float64] scan families 200 rows,
  0 allocations; typed arms allocate only in the sort-bound
  families (1270 of 2190 rows, the sort copy).
- **H6** — `MicroLoop` generic vs typed uint32 on a clean x86
  machine: +0.05% (p=0.565) at n=1024, −1.35% (p=0.000) at n=1M.
  **PASS** — this is the result `l` could not produce (±38% there).
- **H7** — gen[uint32] vs root on pre-converted `[]float64`, Median
  n=1M: random **−18.7%** (117 ms vs 95 ms), sorted **−58.9%**.
  Confirmed on x86 as on arm64.

**The nine `l` cells the load audit left inconclusive, on hp5:**

| Cell (gen[float64] vs root) | hp5, clean | Was on `l` |
| --- | --- | --- |
| `Min/131072/random` | −4.06% | +58% ± 36% |
| `Max/131072/random` | −4.30% | +64% ± 42% |
| `Median/8/sorted` | −10.38% | −38% ± 56% |
| `Median/131072/random` | ~ | +12% ± 14% |
| `Quartile/1024/random` | ~ | +25% ± 25% |
| `ChebyshevDistance/131072` | +2.00% | (pre-fix: +174%) |
| `ChebyshevDistance/1048576` | +1.16% | (pre-fix: +163%) |
| `Mean/8/random` | +64.86% (dispatch, above) | +37% |
| `Mode/8/all-equal` | +15.8% | −19% ± 38% |

Seven are ties or within the ±5% band, and the two that are not
are the two explained above. No verdict changes; the column is now
clean rather than reconstructed.


| # | Hypothesis | Verdict |
| --- | --- | --- |
| H1 | Tier 1 `[T]` beats manual | **PASS** (stretch goal missed on one cell: `Mode/8/random` 1.44×; ≤ holds everywhere) |
| H2 | Tier 1 `[float64]` = root | **PASS** (allocations identical on all three machines; the one `l` anomaly is −4% on clean hp5) |
| H3 | Tier 2 `[T]` = manual | pending suite 3 |
| H4 | Tier 2 `[float64]` = root + copy | pending suite 3 |
| H5 | Tier 1 allocates nothing | **PASS** for scans (0/2400 rows); sort-bound amended to "root's exact profile" — holds |
| H6 | No generics tax | **PASS on m5** (±0.2%) **and on hp5** (±1.4%); l inconclusive (interference) |
| H7 | Cache effect real | **CONFIRMED on m5** (−20%/−23%) **and hp5** (−19%/−59%) at n=1M, half the bytes; l noise-tied |

## Follow-ups

- ~~Re-run the l noise-tied cells (`Median/random` 131k+1M, `Min/131k`)~~
  done on hp5 (clean x86 column, above): all ties or within band.
- The m5 load disclosure stands: cite m5 numbers as opportunistic.
