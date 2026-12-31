# Algorithmic performance results

One row per work package of `perf-implementation-plan.md`. Every
number is head against base on an idle machine through the harness
(`nix run .#perf-ab -- <base-rev> '<pattern>'`): the same test
files on both sides, count=10, `-cpu 1`, two code layouts, the
`benchstat` verdict. "Old" is the base revision named in the run,
"new" the commit named in the row. A cell is quoted as a range when
its ratio moves by more than ten points between the layouts
(`load-audit.md`, rule 4).

| Item | Target | Measured on hp5 | Verdict | Commit | Run |
| --- | --- | --- | --- | --- | --- |
| P1 `Describe`, one sort | n=1M, 9 percentiles: ≥ 4×; n=8, 1 percentile: ≤ +10% and ≤ +1 allocation | **8.4×** (float64) and 8.3× (uint32) on random data; 3.2× and 3.6× on sorted data; bad-news case −1.9%, 0 allocations | **Kept.** Target met on random data; on sorted data the win is bounded below 4× by the five scalar passes (P1 below) | `abd0de3` | `runs/20261230-2041-perf-BenchmarkGenDescribe-hp5` |

## P1 — `Describe` sorts the data once

Old is `7b6b8a0`, new is `abd0de3`, hp5 at load 0.08 to 1.02
(idle threshold 4.0), go 1.27.5. The old path called the delegated
`Percentile` once per requested percentile, each call converting,
scanning, copying and sorting the data again; the new path builds
the sorted `float64` image once and reads every percentile from it.
No cell moved more than 1.1 points between the two layouts, so the
figures are single numbers (layout 1 in brackets where it differs).

**Target shape — n=1,048,576, nine percentiles**

| Type, data | Old | New | Speed-up |
| --- | --- | --- | --- |
| float64, random | 1,054.5 ms | 125.3 ms | **8.4×** |
| uint32, random | 1,080.3 ms | 131.0 ms | 8.3× |
| float64, sorted | 40.3 ms | 12.5 ms | 3.2× |
| uint32, sorted | 63.3 ms | 17.6 ms | 3.6× [3.7×] |

At n=131,072 (random) the float64 speed-up is also 8.3× (88.0%
faster); at n=1024 it is 7.6× random and 3.5× sorted; at n=8 it is
3.8× (float64) and 4.2× (uint32).

**Nine percentiles now cost what one costs.** float64, n=1M,
random: one percentile 125.2 ms, nine 125.3 ms. The percentiles add
nothing to the cost of the one sort they share.

**Memory.** n=1M, nine percentiles: float64 allocates 8 MiB per call
against 72 MiB (3 allocations against 15); uint32 allocates 24 MiB
against 160 MiB (5 against 26). For `uint32` the image is the
conversion itself, sorted where it is, so even the one-percentile
case allocates one array fewer (5 against 6).

**Must-not-regress case — n=8, one percentile**

| Type, data | Old | New | Change | Allocations |
| --- | --- | --- | --- | --- |
| float64, random | 371.9 ns | 364.6 ns | −1.9% (p=0.000) | 3 → 3 |
| float64, sorted | 306.4 ns | 308.2 ns | +0.6% [+1.4%] | 3 → 3 |
| uint32, random | 451.8 ns | 392.7 ns | −13.1% | 6 → 5 |
| uint32, sorted | 408.1 ns | 351.0 ns | −14.0% | 6 → 5 |

Within the +10% allowance, with no added allocation. The uint32
gain is the array the old path copied and the new one does not.

**Finding: the win on sorted data is bounded below the target.**
`sort.Float64s` takes a cheap path on already-sorted input, so each
of the eight sorts the old path made on sorted data cost about
3.5 ms ((40.3 − 12.2) / 8) against 115 ms on random data. The
fixed cost that remains — the five summary passes, the copy and one
sort, 12.5 ms — is most of the old time on that input, and no
one-sort design can do better than about (12.2 + 8 × 3.5) / 12.5 =
3.2× there. The target was registered without naming a data
pattern; it is met on random data and not on sorted data, and the
sorted figure is bounded by construction rather than by anything
left on the table. Recorded in the tracker as a partial miss.

**Inconclusive cell.** float64, n=1M, sorted, one percentile: old
12.21 ms, new 12.77 ms in layout 0 (+4.6%, ±5–6%) and 12.53 → 12.58
in layout 1 (+0.4%). Inside the ±5% band, differing between
layouts, and with no mechanism — at one percentile both sides do
identical work — so it is recorded and not treated as a regression.

**Exactness.** Every percentile is the same `float64` bit for bit
as the delegated call returns: the image is sorted with the root
package's own sort (so the two signed zeros land in the same order)
and read with the root package's formula, expression for
expression. The oracle (`gen/describe_oracle_test.go`) holds the
straightforward implementation as its reference and agrees with it
on fixed corner cases and on random input from all eleven oracle
patterns over six types, on amd64 and on arm64 (where the compiler
may fuse multiply-add; it fuses both sides alike).
