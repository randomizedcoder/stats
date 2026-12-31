# Review record — `1fb911c`, moving extrema with a monotonic deque

Reviewed 2026-12-30. The review verified the commit independently
rather than reading it: an idle-machine A/B run, a finer crossover
map than the commit carried, and a seeded random differential
oracle. Raw files: `runs/20261230-1700-hp5-moving-deque/`.

## What the commit does

`gen.MovingMin` and `gen.MovingMax` keep the per-window scan for
small inputs and, when `window >= 32 && windows >= 64`, compute every
window's extremum with a monotonic deque: each index enters and
leaves the deque at most once, so the whole call is O(n) instead of
O(n·w). Equal values keep the oldest index (which preserves signed
zeros and NaN payloads exactly as the scalar `Min`/`Max` return
them). A deque of up to 64 indexes lives on the stack.

## Measured — base against head on idle hp5

Base `8915ba4`, head `1fb911c`, n=100,000 random values, count=10,
`-cpu 1`, load 0.00 before the run. `benchstat` deltas.

| window | float64 scan → deque | uint32 scan → deque |
| ---: | --- | --- |
| 3 | ~ | +4…+9% (same code on both sides; build layout) |
| 16 | ~ (3.40 → 3.41 ms) | ~ |
| 32 | 5.35 ms → 1.73 ms (**3.1×**) | 2.42 ms → 1.52 ms (**1.6×**) |
| 64 | 10.30 ms → 1.72 ms (6.0×) | 5.55 ms → 1.51 ms (3.7×) |
| 100 | 14.26 ms → 1.72 ms (8.3×) | 8.60 ms → 1.51 ms (5.7×) |
| 1000 | 100.8 ms → 1.73 ms (**58×**) | 83.5 ms → 1.50 ms (**56×**) |

`max` matches `min` within 2% at every window. The commit's own
table, measured on `l` at load 39–41, gave 82× / 71× / 59× / 37×;
the loaded base scan was inflated. **The idle figures above are the
citable ones.**

Other inputs at window 1000:

| input | scan → deque |
| --- | --- |
| NaN every 50 values | 5.51 ms → 1.64 ms (3.4×) |
| rising (sorted) | 94.7 ms → 0.68 ms (139×) |
| all equal | 94.8 ms → 0.68 ms (139×) |
| all NaN | 0.24 ms → 0.70 ms (**3.0× slower**) |

Costs, reproduced exactly: one extra allocation when the window
exceeds 64 (2 vs 1; +8 KiB at window 1000), and the all-NaN
regression — the scan returns at each window's first element, while
the deque does bookkeeping for every element. It is bounded (linear,
about 7 ns per element against 2.4) and pathological; disclosed in
the commit and kept.

## The crossover, measured more finely

The head tree still scans below window 32, so the deque's time at
those windows is read from where it *is* measured — and it is flat
there: 1.73 ms for `float64` and 1.50 ms for `uint32` at every window
from 32 to 64 (and on to 1000). The crossover is where the scan's
line crosses that level.

| window | scan, float64 | scan, uint32 |
| ---: | --- | --- |
| 8 | 1.52 ms | 0.60 ms |
| 12 | 2.34 ms | 0.87 ms |
| 16 | 3.43 ms | 1.16 ms |
| 24 | 4.59 ms | 1.74 ms |
| 28 | 5.48 ms | 2.73 ms |
| 32 | 5.35 ms | 2.42 ms |
| deque, flat | **1.73 ms** | **1.50 ms** |

For `float64` the scan costs more than the deque from window 12 on
(1.35× at 12, 2.0× at 16); for `uint32`, whose scan is cheaper,
only from about window 24 (1.16× at 24, 1.8× at 28). The predicate
`window >= 32` is safe for every type but leaves a 2–2.5× win
unused for floats at windows 16–31. The constants are to be set
from a forced-on measurement at these windows (work package P3);
the table shows where to look, not the final values.

The second constant, `windows >= 64`, is well placed. At window 32
on `float64`:

| windows | path | head | base (always scan) |
| ---: | --- | --- | --- |
| 63 | scan | 2.68 µs | 2.62 µs |
| 64 | deque | **1.14 µs** | 2.66 µs |
| 96 | deque | 1.60 µs | 4.10 µs |
| 161 | deque | 2.58 µs | 7.09 µs |

The deque already wins 2.3× at the first count it is enabled, so
there is nothing to recover by lowering it.

## Correctness

The committed tests are a real differential oracle: bitwise against
the scalar `Min`/`Max` per window, across the 31/32/63/64/65
crossovers, with signed zeros, two NaN payloads, ring wrap, sorted
and reversed input, a named `uint64` type, and an input-purity check.
Statement coverage of the new code is 100%.

For the review a seeded random differential was run as well
(not committed; it is a P0 task): 15 PCG seeds × 60 trials × 7 input
patterns — plain, NaN payloads, signed zeros, ±Inf including equal
infinities, extreme magnitudes (`Ldexp` ±1000), a three-value
alphabet, all-NaN — with n up to 420 and window uniform in [1, n]:
**1,800 cases, bitwise equal to the scalar reference, and to root's
`MovingMin`/`MovingMax` for every non-NaN value.**

One difference from root is real and not the commit's: `gen.Min`
returns the NaN it finds (the first NaN's own payload) where root's
`Min` returns the canonical NaN. That is `gen`'s documented scalar
behaviour (`gen/mode.go`'s neighbour in the deviations table), and
the deque path reproduces it faithfully.

## Findings

1. **Verdict: correct, keep.** Algorithm, NaN and tie handling,
   allocation behaviour and disclosure all check out.
2. **Unguarded.** No permanent suite exercises the new path — suite 2
   benchmarks the moving families at window 4. A wide-window cell
   belongs in suite 2 (P0).
3. **Crossover conservative.** A type-aware threshold would recover
   2–2.5× for floats at windows 16–31 (P3).
4. **Cite the idle numbers.** The results section added by the
   commit should quote the hp5 run, or both runs with the load
   disclosed, per `load-audit.md`.
5. **Tests: add the random oracle.** The fixed vectors are well
   chosen; the seeded differential covers the long tail and should
   be committed (P0).
