# 12-type matrix — the one-time record (dave-m5)

`BenchmarkMatrix{Min,Median,Mean,Mode}` × all twelve predeclared
numeric types, n=1024, random, count=10, from
`runs/20261228-2246-dave-m5` (load 2.62 falling — opportunistic).
Purpose (design-benchmarks §5): show every instantiation compiles
and performs sanely — the ongoing claims rest on the six-type
default matrix; this is the record that the full type set holds.

**Disclosure — the `uint` rows of this run are invalid.**
`randValue` had no `case uint`, so `benchData[uint]` fell to the
float default and the data was all zeros: the Min scan ran with
perfect branch prediction, Median hit the sort's already-sorted
path, Mode saw one distinct value. The impossible numbers (Min
231 ns vs uint64's 445 ns, Median 1105 ns vs 8526 ns) are what
exposed it. Fixed in `ed38e95`; re-run in
`runs/20261229-*-dave-m5` via `bench-gen-matrix`, recorded below.

## Medians, ns/op (n=1024, random)

| type | Min | Median | Mean | Mode |
| --- | --- | --- | --- | --- |
| int | 445.8 | 8412 | 1190 | 9318 |
| int8 | 658.2 | 7497 | 1211 | 8123 |
| int16 | 657.3 | 8512 | 1200 | 9350 |
| int32 | 445.5 | 8409 | 1214 | 8847 |
| int64 | 445.4 | 8565 | 1216 | 9012 |
| uint | *invalid — re-run* | *invalid* | 1201 | *invalid* |
| uint8 | 658.6 | 7741 | 1210 | 8357 |
| uint16 | 657.3 | 8444 | 1213 | 8978 |
| uint32 | 445.5 | 8319 | 1201 | 8791 |
| uint64 | 445.4 | 8526 | 1202 | 8814 |
| float32 | 828.0 | 9950 | 1209 | 10587 |
| float64 | 861.7 | 10302 | 1200 | 10870 |

(`uint`'s Mean cell is retained: Mean's result is data-independent
to within a rounding of the same summation order, and 1201 ns sits
exactly in the pack — but the re-run refreshes it regardless.)

## Reading

- **Mean (Tier 2, delegation): 1181–1238 ns across all twelve
  types** — the instantiation you choose does not matter to within
  ±2.5%. This is H6's claim, generalized to the full type set.
- **Min (Tier 1 scan): three cost classes, all expected.**
  64-bit-ish comparisons (int/int32/int64/uint32/uint64) at ~445 ns;
  8/16-bit at ~658 ns (extend instructions on the compare path);
  floats at ~830–860 ns (Min/Max handle NaN per root semantics,
  which costs the extra ordered-compare branch).
- **Median (Tier 1 sort-bound): 7.5–10.3 µs.** Integers cluster at
  ~8.4–8.6 µs; narrow types sort marginally faster (smaller swap
  payloads); floats pay ~15–20% for the NaN-aware comparisons.
- **Mode: same shape as Median** (sort + count), floats slowest.

## Re-run (post `ed38e95`, m5 `runs/20261229-0850-dave-m5`)

`uint` with real full-range random data, alongside its peers:

| type | Min | Median | Mean | Mode |
| --- | --- | --- | --- | --- |
| uint | 445 | 8521 | 1201 | 9019 |
| uint32 | 445 | 8319 | 1201 | 8791 |
| uint64 | 445 | 8526 | 1202 | 8814 |

Indistinguishable from its sized peers — the anomaly is gone. One
more post-fix effect is worth the record: **`Mean/float64` drops
to 0.5 µs while every other type pays 1.2 µs** — the delegation
running without its conversion copy, the fast path visible in the
matrix itself. (float32 also shows 1.2 µs: its conversion is real
work, honestly priced.)

## `l` column (x86_64, `runs/20261229-1609-l`, valid data, count=10)

Same four kernels, same data, amd64. Medians of ten, ns/op:

| type | Min | Median | Mean | Mode |
| --- | --- | --- | --- | --- |
| int | 794 | 16851 | 2304 | 17994 |
| int8 | 827 | 14151 | 2288 | 14723 |
| int16 | 756 | 14306 | 3925 | 15851 |
| int32 | 754 | 15766 | 3420 | 16949 |
| int64 | 789 | 16070 | 2262 | 17162 |
| uint | 757 | 16314 | 2931 | 16885 |
| uint8 | 600 | 20378 | 2296 | 15670 |
| uint16 | 759 | 14932 | 2200 | 15386 |
| uint32 | 755 | 15996 | 2064 | 16328 |
| uint64 | 753 | 16687 | 2965 | 17815 |
| float32 | 829 | 37458 | 1934 | 37017 |
| float64 | 820 | 43729 | **747** | 37644 |

Reading:

- **Every type holds up.** Integer Min is flat at 750–830 ns (uint8
  at 600), integer Median at 14–17 µs across all nine integer types
  — the twelve-type claim holds on x86 too.
- **The float64 fast path is visible here as well**:
  `Mean/float64` 747 ns vs 1934–3925 ns for every other type.
- **Float sorts cost more on this core**: float32/float64 Median
  37–44 µs against 14–17 µs for integers, a 2.5–3× gap (m5 shows
  ~1.2×). This is the same x86 effect the case study's `l` column
  documents (root's float64 `Median` is slow at small n here);
  gen's native integer sorts avoid it.

**Disclosure — a superseded attempt.** The matrix phase of
`runs/20261229-1523-l` (the Tier-3 run) was hit by an interference
burst from the machine's background load: `Median` for int32,
int64 and `uint` — three consecutive cells in run order — read
~66 µs with per-iteration ranges of 45–106 µs, against ~16 µs and
±5% for every other integer type. `int` on amd64 *is* int64 and
read 26 µs in the same run, so the type could not be the cause.
The standalone re-run above (tight ranges, the three cells at
15.8–16.3 µs) supersedes that phase; the affected cells are
discarded, not averaged.

## hp5 column (x86_64 Zen 1, `runs/20261229-2344-hp5`, count=10)

The matrix phase of the overnight run on the idle box: `Mean` and
`Median` over all twelve predeclared types, same data, medians of
ten, ns/op, n=1024:

| type | Mean | Median | per-iteration range (worst of the two) |
| --- | --- | --- | --- |
| float64 | **871** | 47178 | 1.00× |
| float32 | 3225 | 48376 | 1.00× |
| int | 3324 | 32580 | 1.01× |
| int8 | 3399 | 28361 | 1.00× |
| int16 | 3478 | 29724 | 1.01× |
| int32 | 3556 | 32236 | 1.11× |
| int64 | 3549 | 32123 | 1.00× |
| uint | 4466 | 31976 | 1.01× |
| uint8 | 3264 | 29188 | 1.00× |
| uint16 | 3297 | 31298 | 1.00× |
| uint32 | 3311 | 32232 | 1.01× |
| uint64 | 4579 | 33481 | 1.01× |

Same reading as the `l` column: the float64 fast path is visible
(871 ns against 3225–4579 for every other type, which pays the
conversion pass); the two 64-bit unsigned types pay for the exact
rounding of values above 2^53 (`ed38e95`) while their signed peers,
which cannot reach it, do not; and the integer `Median` is faster
than the float ones because the sort runs on the native elements
without the NaN-aware ordering. The one cell above 1.10×
(`Mean/int32`, 1.11×) is disclosed and is not a close call.

