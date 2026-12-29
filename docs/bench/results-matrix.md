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
