# Design: benchmarks for the generics port

Branch: `generics-design` · Status: draft for review · Companion to
`docs/design-generics.md` (§5.5 there sketches the intent; this document
is the full design). No benchmarks are written here — implementation
planning follows this document.

## 1. Purpose

The generics port asks a reviewer to accept three performance claims.
The benchmark suite exists to prove or refute them, with numbers a
skeptic can reproduce:

1. **No regression for existing float64 users** — the root package
   stays as fast as it is today (this is the claim upstream will care
   about most).
2. **The generic API is the right tool for non-float64 data** — for a
   `uint32` user, `gen.Median(data)` should be at least as fast as the
   convert-to-float64 pipeline they write by hand today.
3. **Every cost the design accepts is quantified** — the Tier 2/3
   delegation pattern (design-generics §3.6) pays one conversion per
   call; the benchmarks measure exactly what that costs, so nobody has
   to guess.

Benchmarks here are experiments with pre-registered hypotheses and
acceptance criteria (§3), not marketing. Several of them exist to
confirm *bad* news (the float64 wrapper overhead is real and should
show up), because a suite that can only produce good news measures
nothing.

## 2. Theory: why generics are sometimes faster, and when they are not

The motivating observation — "I've seen generics be faster" — is real,
but the mechanism is rarely what people assume. On this toolchain
(go1.27.4, amd64) the following were verified directly, not assumed
(micro-experiment: `sum[T Number]` vs typed loops over 1024 elements):

**What the compiler actually does.** A generic function is compiled
once per *GC shape* of its type arguments, with a small read-only
dictionary passed as a hidden argument. For numeric types the shapes
are effectively per-type — `go tool nm` on a binary containing
`sumGeneric` instantiated with `uint32`, `int32`, `float32` and
`float64` shows four distinct stencils (`main.sumGeneric[go.shape.uint32]`,
`…[go.shape.float32]`, …) plus four dictionaries. Arithmetic inside the
stencil is direct machine code, not dictionary dispatch: the generic
`float64` sum measured 743 ns/op against 742 for the typed loop; the
`uint32` pair, 283 vs 286. Generic functions also inline — with default
compiler flags the entire `sumGeneric` call inlined away. **Zero
overhead is the measured baseline, not the hope.**

So where do the big generic speedups people have seen come from?
Almost always from what generics *replace*:

- **Interface boxing** — storing values in `any`/`interface{}`
  allocates (except small integers) and forces indirect dispatch.
  Generic code keeps values in registers. *Not applicable here*: the
  root API takes `Float64Data`, a concrete slice type, so the root
  package never pays this. This is why `gen[float64]` will not beat
  the root — see below.
- **Reflection** — `LoadRawData`'s world. Generic code does none.
- **Manual conversion pipelines** — today a `uint32` user must
  allocate a `[]float64`, convert, call, convert back. That is 1-2
  allocations and 2 extra O(n) passes the Tier 1 generic path simply
  does not perform, plus a precision cliff above 2^53.

And one effect that is arithmetic, not compilation: **integer word
size**. The same chained-sum loop measured 283 ns/op on `uint32`
(1-cycle add latency, half the memory traffic) vs 743 on `float64`
(~4-cycle add latency on the loop-carried dependency). For large
inputs a Tier 1 pass over `[]uint32` touches half the bytes of the
equivalent `[]float64` pipeline — a cache-bandwidth win that compounds
with n.

**Honest expectations, therefore:**

| Path | Expectation |
| --- | --- |
| Tier 1 `[T ≠ float64]` vs manual conversion | gen wins — no allocation, no extra passes, exact arithmetic |
| Tier 1 `[float64]` vs root | ≈ equal — both copy + sort; sort differs (`slices.Sort` vs `sort.Float64s`) but is equivalent machinery |
| Tier 2 `[any T]` vs manual conversion | ≈ equal by construction — delegation performs the same convert/kernel/convert ops the manual path does |
| Tier 2 `[float64]` vs root | root + one conversion copy — the known cost; the point of H4 is to quantify it |

If Tier 2 `[float64]` overhead proves material, there is a known
design lever short of restructuring: an identity fast path via
`any(input).([]float64)` — converting a slice to `any` copies the
3-word slice header, not the elements, and the assertion succeeds
exactly when `T` is `float64`, making the delegation allocation-free.
The benchmark design does not assume this lever is needed; H4 decides.

## 3. Hypotheses and acceptance criteria

Each hypothesis names the suite that tests it and what a failure
means. "Within noise" is §6's band: median delta within ±5% with
p < 0.05 via benchstat, or better.

| # | Hypothesis | Acceptance criterion | If it fails |
| --- | --- | --- | --- |
| H1 | Tier 1 on any `T` beats the manual conversion pipeline | gen ≤ manual at every size, every pattern; ≥ 2× at n=8 | Tier 1 design error — re-examine copies/sorts |
| H2 | Tier 1 `[float64]` matches root | within noise at every size | Investigate `slices.Sort` vs `sort.Float64s`; consider sharing code |
| H3 | Tier 2 `[any T]` matches manual | within noise at every size | Wrapper bug — an extra copy or pass crept in |
| H4 | Tier 2 `[float64]` = root + one copy | ≤ root + 15% at n=1k | Pull the identity fast-path lever (§2); amend design-generics §3.6 |
| H5 | Tier 1 allocates nothing | `AllocsPerRun == 0` for Min/Max/Sum/Median/Mode on every type (errors path aside) | Fix the allocation, not the test |
| H6 | Stencil/dictionary overhead is invisible | generic loop within ±2% of typed loop (micro suite, §7.5) | Document the toolchain regression; it has happened before in Go's generics history |
| H7 | Cache effect is real (exploratory) | at n=1M, gen Tier 1 `[uint32]` ≤ root on pre-converted `[]float64` (arm P) | No consequence — informational only |

H1-H3 are the acceptance case for upstream: they say "switching to the
generic API costs a float64 user nothing and gains a `uint32` user
everything the design promised."

## 4. The arms

Every statistic is benchmarked in up to four arms. All arms for a
statistic live in the same test binary, so their A/B comparison is
intra-run (one table, no cross-machine pairing needed); the
commit-to-commit comparison (does `gen` drift over time?) is handled by
upstream's existing `bench-compare.sh`, which pairs base/head by
top-level benchmark name.

- **Arm N — native**: the root function on `Float64Data`. Upstream's
  existing benchmarks (`BenchmarkMedianSmallFloatSlice`, …) are this
  arm and their names are not touched — they are the CI regression
  ratchet and renaming them breaks base/head pairing.
- **Arm G — generic**: `gen.Fn[T]` across the type matrix (§5).
  Includes a `root` sub-arm (root on the same data) so every
  comparison table is self-contained.
- **Arm M — manual**: the idiomatic pipeline a user writes today,
  written once as a named helper and shown in full (below), so the
  baseline is auditable and not a strawman:

  ```go
  // medianUint32Manual is what a uint32 user writes today: convert,
  // call the float64 library, convert back. It is also what gen.Median
  // must beat (H1) or match (H3).
  func medianUint32Manual(d []uint32) (uint32, error) {
      f := make([]float64, len(d))
      for i, v := range d {
          f[i] = float64(v)
      }
      m, err := stats.Median(f)
      return uint32(m), err
  }
  ```

- **Arm P — pre-converted (exploratory, H7 only)**: root on
  `[]float64` data prepared *outside* the timed region. Isolates
  compute cost from conversion cost; no acceptance rides on it.

## 5. Datasets

Deterministic, seeded, shared across arms by construction (same
generator, same seed, same size), built at package scope so setup never
runs inside `b.N`.

- **Sizes**: `8` (allocation-dominated), `1024`, `131072` (128 KiB —
  L2-ish), `1048576` (1 Mi elements — memory-bandwidth regime).
- **Patterns**: `random` (seeded `rand.New(rand.NewSource(1))` — never
  the global source, never time-seeded), `sorted`, `reversed`,
  `all-equal` (adversarial for mode/quickselect paths), `sawtooth`
  (mass duplicates, mode-friendly).
- **Value ranges per type**: `uint8` spans [0, 255]; `uint32` spans the
  full range including values near 2^32-1; `int32` mixes signs;
  `float32` in [0, 1); `float64` in [0, 1). Extreme-magnitude and
  subnormal float datasets are *correctness* territory (the parity
  oracle) and are excluded from timing suites except the kernel
  micro-suite (§7.5), which exists to quantify, not to gate.
- **Type matrix default**: every suite runs `float64, float32, int32,
  uint32, int64, uint64`; narrower types (`int8`, `uint8`) join where
  the range matters (Sum/Product overflow, Mode). The full 12-type
  matrix runs in the phase-1 report once, then the default matrix in
  CI, so the matrix doesn't drown the runners.

## 6. Methodology

- **Anti-DCE, enforced**: results are stored in `benchmarkSink` — the
  root package's convention, where `TestBenchmarksWriteSink`
  AST-verifies every benchmark writes it. The `gen` package gets its
  own sink and its own copy of that checker (the root one only globs
  the root directory); typed results are stored via
  `benchmarkSink = float64(v)` so one sink serves all types and the
  checker needs no changes.
- **`-benchmem` always**; `B/op` and `allocs/op` are part of every
  hypothesis (H5 especially).
- **`-cpu=1`** for the new suites: these are serial algorithms; a
  single P removes scheduler noise. Upstream's existing benchmarks keep
  their current settings — untouched is the rule.
- **Repetition**: local acceptance runs use `-count=10`; CI keeps
  upstream's 6 rounds via `bench-compare.sh` (which also alternates
  sides per round to cancel slow machine drift — reuse, don't
  reimplement).
- **Noise band**: a difference is real only if benchstat reports
  p < 0.05 and the median delta exceeds ±5%; ±5% is "within noise" for
  H2-H4 and ±2% for the H6 micro suite.
- **Environment**: benchmarks run in `nix develop` (pinned Go
  1.27.5) with the process pinned to one core
  (`taskset -c 0 go test -bench=…`), and the environment is disclosed
  in every results file. Frequency governors are not forced —
  interleaved rounds absorb drift — but the report records the governor
  state. The two CI architectures (amd64, arm64 in `bench.yml`) stay,
  because float behavior differs (FMA).
- **Load disclosure (amended 2026-12-29)**: the run's own
  `environment.txt` load average is the sole authority and is quoted
  verbatim in every results table — never a recollection. A cell
  whose benchstat interval is ≥ ±5% is inconclusive on that machine
  regardless of p-value, and the cleanest machine decides it. A run
  that starts above ~0.5× the machine's thread count is disclosed
  as loaded and its long cells (≥ 10 ms/op) are suspect by default.
  Adopted after the `l` column's early runs were found labelled
  "idle" against their own recorded load of 15 and 36
  (`docs/bench/load-audit.md`).
- **Run tiers (amended 2026-12-29)**: iterate on the dev tier
  (`nix run .#bench-gen-dev`: count=5, 300 ms benchtime, sizes
  ≤ 131072, suites 1–4 and the case study, ~20 minutes), scope a
  single family with `BENCH_PAT` plus `BENCH_COUNT=5
  BENCH_MAX_N=131072` on `bench-gen-pat` for a matter of minutes,
  and accept on the full tier (count=10, every size, `nix run
  .#bench-gen`) once per milestone. The measured shape behind it:
  most of a run's wall time is the per-cell ramp-up Go performs to
  find `b.N`, paid once per cell per count (on hp5, count=3 at 1 s
  took 48 minutes, of which 9 were timed loops), so the cell count
  and the benchtime matter more than the count; the n=1M cells are
  a quarter of every suite's cells and 92% of suite 4's time; and
  KendallTau's n=1M cell alone is over an hour per arm while
  carrying a ±12% interval — so it is opt-in
  (`BENCH_KENDALL_FULL=1`). **Count 5 is the floor, not a
  convenience**: benchstat's Mann–Whitney test cannot reach
  p < 0.05 below four samples per side — at three, the best case
  is p = 0.10 and every cell reads "~" however large the effect.
  The dev tier resolves changes of roughly ten percent and up; it
  cannot establish a noise-tie, so no gate is ever read from it.
  `environment.txt` records the tier on every run. Short runs are
  also the answer to a shared machine: a twenty-minute run
  contaminated by a load burst is cheap to repeat, a two-hour one
  is not.
- **No constants**: all timed inputs come from package vars; nothing
  the compiler could fold; results always reach the sink.

## 7. Benchmark inventory

Naming: `BenchmarkGen<Foo>` carries sub-benchmarks
`b.Run("root/1024/random")`, `b.Run("uint32/8/sorted")`, …;
`BenchmarkManual<Foo>` and `BenchmarkPreconv<Foo>` follow the same
scheme. Sizes and patterns in the name make every benchstat row
self-describing and keep `BENCH_FILTER` (bench-compare's regex)
usable per family.

Each suite lands in the same phase as the functions it covers
(design-generics §4), so no phase merges without its numbers.

1. **Tier 1 core (phase 1)** — `Min`, `Max`, `ArgMin`, `ArgMax`,
   `Sum`, `Mode`, `Median`: arms N, G, M (P for Median, H7). The
   flagship tables: these decide H1, H2, H5.
2. **Tier 1 rest (phase 2)** — `PercentileNearestRank`, the
   cumulative and moving families, `Range`, `Diff`, `Clip`,
   `Winsorize`, `Sample`/`StableSample`, `ChebyshevDistance`: arms
   N, G, M.
3. **Tier 2 (phase 3)** — `Mean`, the variance/standard-deviation
   families, `Percentile`, `Quartile` + quartile-derived
   (`InterQuartileRange`, `Midhinge`, `Trimean`), `Covariance`,
   `WeightedMean`, `MedianAbsoluteDeviation`: arms N, G, M — the H3
   "same ops by construction" confirmation, per family.
4. **Tier 3 (phase 4)** — `Correlation`/`Pearson`/`Spearman`,
   `Entropy`, `Sigmoid`/`SoftMax`, regression: arms N, G, M on the
   float types only (the constraint set is `Float`).
5. **Micro suite (lands with phase 1, permanent)** — the H6
   regression guard and the cost accounting behind every wrapper:
   `Convert/toF64/uint32`, `Convert/fromF64/uint32`,
   `Sort/slices-float64` vs `Sort/sortpkg-float64`,
   `Sort/slices-uint32`, `Diff/conditional` vs `Diff/naive-unsigned`
   (the wraparound-safe idiom's cost), `IsNaN`, and
   `Loop/generic-uint32` vs `Loop/typed-uint32` vs
   `Loop/generic-float64` (the theory check, re-run forever so a
   toolchain change that reintroduces dictionary costs gets caught).
6. **Case study (phase 5)** — the motivating scenario end to end:
   "median of a uint32 sensor array" as arm M vs arm G at
   n = 8/1024/1048576, and a float32 pipeline (mean → stdev → zscore)
   staying float32 via gen vs converting to float64 and back. This is
   the table that goes in the upstream PR description.

## 8. Reporting

Every phase's results land in `docs/bench/results-<phase>.md`,
committed, with:

- the environment block: `go version`, CPU, governor, core pinning,
  `nix develop` disclosure;
- one table per suite: arm × type × size, `ns/op`, `B/op`,
  `allocs/op`, delta vs arm M and vs root, benchstat p-value;
- the hypothesis scoreboard (§3) filled in: which ACs passed;
- interpretation per the bands in §6 — no narrative spin; a suite that
  finds bad news reports it (that is what it is for).

Template:

```markdown
## Median (phase 1)
| arm | type | n=8 | n=1k | n=128k | n=1M |
| --- | --- | --- | --- | --- | --- |
| root | float64 | … | … | … | … |
| gen  | float64 | … | … | … | … |
| gen  | uint32 | … | … | … | … |
| manual | uint32 | … | … | … | … |

H1: PASS (gen ≤ manual at all sizes; 3.1× at n=8)
H5: PASS (0 allocs/op on every Tier 1 row)
```

## 9. CI and Nix wiring (planned, not built in this phase)

- Upstream's `bench.yml` needs no workflow changes: it runs
  `scripts/bench-compare.sh`, which enumerates top-level benchmarks
  from the built test binary — the new `BenchmarkGen*` families join
  automatically, on both architectures, with warnings at > 35%.
- Nix apps, mirroring xtcp2's pattern: `nix run .#bench-gen-smoke`
  (quick pass, `-benchtime=100ms`, every family) and
  `nix run .#bench-gen` (the acceptance run: `-count=10`, `taskset`,
  writes `docs/bench/` artifacts). The alloc guards (H5) are plain
  tests and run in the existing `checks.go-test` with no new targets.
- Optional ratchet (decide after phase 1): commit a benchstat baseline
  and have CI report drift in the summary, the way upstream already
  does for base-vs-head.
- **A third, controlled arm64 environment — the dave-m5 machine**: a
  local Apple Silicon box (aarch64-darwin, T6050) with Nix, synced
  from `l` by an app (`nix run .#sync-m5`). CI's two runners are
  shared and noisy; `l` + dave-m5 give two controlled, same-
  `flake.lock`-pinned-toolchain environments, with Apple Silicon
  exercising the FMA fusion difference `bench.yml` calls out. Every
  phase's results file carries both machines' blocks; CI arm64
  (ubuntu-24.04-arm) stays the corroborating third point. The flake
  grows an `aarch64-darwin` system for this, with two documented
  deviations: no `taskset` on darwin (interleaved rounds absorb
  drift) and the `go-race` check is Linux-only (`pkgs.gcc` does not
  exist on aarch64-darwin). dave-m5 is a shared work Mac — runs are
  opportunistic, and each results file discloses its load average.
- **A fourth environment, an idle x86 box — hp5** (amended
  2026-12-29): `l` turned out to be uncontrollably shared (a qemu
  VM and other sessions' builds; every run before the audit started
  at load 15–36 on 24 threads). hp5 (Ryzen 5 PRO 2400G, Zen 1, x86_64
  NixOS, synced with `nix run .#sync-hp5`, driven by `bench-hp5`)
  is idle and carries the clean x86 column from the phase-1/2
  acceptance run onward (`runs/20261229-1940-hp5`: 0 of 691 cells
  with a per-iteration range above 1.10×). It is unpinned because
  nothing else runs there. It is an older core than `l`, so its
  per-call overheads are larger (the Tier 2 fast-path dispatch is
  ~6 ns at n=8 on Zen 1 against ~1 ns on m5) — a useful stress on
  the small-n cells, not a defect. `benchRun` also records the
  cpufreq governor (Linux) since this machine was added; both x86
  boxes report `performance`.

## 10. Out of scope

- **Correctness** — the parity oracle and tables in design-generics
  §5 own that; benchmarks never assert values.
- **Race and concurrency** — covered by `checks.go-race`; the Tier 1
  algorithms are serial.
- **Compile-time cost** — one note for the record: each instantiation
  adds a stencil to the build; the type matrix default (6 types ×
  ~87 functions) stays well under a second of extra build time, to be
  confirmed once, in the phase-1 report.
- **Parallel/SIMD versions** — out of scope for this port regardless
  of results.

## 11. What comes next

This document is the design. The follow-up implementation plan will
order the work: benchmark helpers (datasets, sinks, arm runners),
suite-by-suite landing alongside the design-generics phases, the nix
apps, and the per-phase results files. Nothing here requires new
machinery beyond what upstream already ships (`bench-compare.sh`,
`benchstat`, the sink checker) — that parsimony is deliberate: the
easier the suite is to audit, the more the numbers are worth.
