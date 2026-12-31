# PR description draft — "feat(gen): add a generic statistics package stats/gen"

(The title is a conventional commit because upstream's `pr-title.yml`
rejects anything else — see `docs/upstream-pr.md` §6.)

Assembled per `docs/upstream-pr.md` §2, with all three machines'
final post-fix columns. Paste target: the PR body (with the tables'
markdown intact).

---

## Body

### Why

Real-world data is not always `[]float64`: float32 sensor pipelines,
uint32/uint64 telemetry counters, int64 aggregates. Today those
callers pay a manual conversion round trip — or silently lose
precision above 2^24 (float32) and 2^53 (float64). `stats/gen`
serves every predeclared numeric type with the same semantics as
the root package, and with native kernels where the type wins
outright:

**Median of a `uint32` array** (native kernel vs the manual
convert → root → convert dance, Apple M5 Pro, count=10):

| n | manual | `gen.Median[uint32]` | delta |
| --- | --- | --- | --- |
| 8 | 44.50n | 23.48n | **−47.2%** |
| 1024 | 11.312µ | 8.654µ | **−23.5%** |
| 1048576 | 64.94m | 51.14m | **−21.3%** |

Two x86_64 machines, same cells: Threadripper PRO **−49.7% / −57.7%
/ −32.1%**; Ryzen 5 PRO 2400G (idle) **−48.8% / −37.0% / −19.8%**.
The larger Threadripper margin is not gen's doing — root's own
float64 `Median` is disproportionately slow on that core at small
n (identical code: 37.6 µs vs 10.7 µs on the M5 at n=1024), and
gen's native uint32 sort does not pay it. Both columns are in
`docs/bench/results-phase4.md`.

Where a call delegates to root, `gen` converts once per direction —
a multi-step pipeline of such calls is still better served by one
manual conversion plus root calls, and the package doc says so.
What `gen` removes is the boilerplate and the silent-precision
traps, and it wins every single-call comparison measured.

### What

- **Three tiers, by what the math allows**: native generic kernels
  where the result is exactly computable in T (`Min`, `Max`,
  `Sum`, `Median` …); delegation wrappers that convert once each
  way and call root (`Entropy`, `Sigmoid`, regressions …) so
  semantics and numerics stay root's; Float-constrained types where
  integers would truncate to 0 — a compile error, not a silent 0.
- **Zero new dependencies**; constraints are local (`gen.Float`,
  `gen.Number`). No `golang.org/x/exp`.
- Root package diff: production code unchanged. `go.mod` moves to
  `go 1.27.4` (generics need ≥ 1.18; the floor is the toolchain
  the benchmark evidence was produced on) plus `godebug
  randautoseed=0`, and two root test files are rewritten for
  Go 1.24+ (`rand.Seed` is a no-op there; the old
  `TestRandomFunctionsLeaveGlobalSourceAlone` cannot pass as
  written — the rewrite keeps the same regression guarantee, see
  the commit message for the mechanics).

### Safety

The parity oracle: for `float64` inputs, every `gen` function must
reproduce root's values, sentinel errors, and allocation profile
call for call (`gen/parity*_test.go`, run on every arch in CI).
The same suite pins the documented deviations (below) so none of
them is an accident. Suite 2 additionally pins the float64 limit
row (2^53) — the delegation boundary is understood and tested.

100% statement coverage (CI's existing gate), including the arm64
matrix: Go compiles generic code per GC shape, and some paths only
behave identically on one arch — canaries cover both (e.g.
`uint64(float64(MaxUint64))` saturates on arm64, wraps on amd64).

### Evidence

Scoreboard (hypotheses pre-registered in
`docs/design-benchmarks.md`; full data and per-phase verdicts in
`docs/bench/`):

| hypothesis | verdict |
| --- | --- |
| Tier 1 `[T]` beats the manual conversion dance | **PASS** — −42…−85% per cell (geomean −63.6%), all three machines, all cells significant |
| Tier 1 `[float64]` = root | **PASS** — noise-tied on all three machines; allocations byte-identical |
| Tier 2 `[T]` = manual | **PASS** — single-input families tied (n=8 pays ~1 ns dispatch, disclosed); two-arg families structurally slower (manual arm exploits a data==weights aliasing gen cannot, disclosed) |
| Tier 2 `[float64]` ≤ root + 15% at n=1k | **FAILED pre-lever** (copies dominate: up to +466%, on the record) → **float64 fast-path lever pulled; PASSES post-fix on both arches** (x86: pre-lever Mean/1k +158% → +0.9%) |
| Half-width data halves the bytes at n=1M | **CONFIRMED** (Median −20…−23%, 4 MiB vs 8 MiB) |
| Tier 3 `[float32]` = manual | **PASS** — every family except LinearRegression (all three machines) and Correlation on x86 (+8…+11%, a two-argument structural gap, disclosed) |
| Tier 3 `[float64]` = root | **PASS at n ≥ 1k** — every family except LinearRegression (all three machines) |

Known structural costs, disclosed rather than hidden:

- **LinearRegression** +44% at n=1k on the M5 (+38…+96% across
  the three machines — the copies are memory traffic, which the
  older x86 core pays more for): `gen.Series[T]` and
  `stats.Series` are distinct named types, so each conversion is a
  mandatory field-wise copy (twice per call). The values and error
  semantics are root's; the allocation profile is root's plus the
  two series copies. This is the delegation boundary, measured and
  documented (`docs/bench/results-phase4.md`).
- **ChebyshevDistance** breached +28…+174% on floats in the first
  run — root cause found (wraparound-safe conditional subtraction
  vs `math.Abs`), fixed (widened `math.Abs` loop for floats,
  wraparound-safe form kept for integers), verified noise-tied.
  The breach, root cause, fix, and re-measurement are all on the
  record (`docs/bench/results-phase2.md`).

Methodology: benchmark sink defeats dead-code elimination;
`count=10` with benchstat; three machines (x86_64 Threadripper PRO
3945WX pinned to one core, x86_64 Ryzen 5 PRO 2400G idle and
unpinned — the clean x86 column — and Apple M5 Pro arm64) with load
and CPU governor recorded per run; any cell with a benchstat
interval ≥ ±5% read as inconclusive on that machine; hypotheses —
including ones designed to find bad news — pre-registered before
any measurement.

### Deviations from root (all pinned by tests, none accidental)

| deviation | where documented |
| --- | --- |
| zero-value + sentinel error where root returns NaN (mean of empty, etc. — gen's `T` has no NaN) | `gen/doc.go`, parity tests |
| single-value inputs: root `Mode` returns the input slice itself (aliasing it); `gen.Mode` returns a fresh one-element slice, honoring the package's no-aliasing invariant | `gen/mode.go` doc comment |
| unsigned `Diff` wraps (subtraction is exact in T; root's float64 cannot represent most uint64 differences anyway) | `gen/diff.go` doc comment |

### Not in scope

Root API changes; `Float64Data` itself going generic;
`golang.org/x/exp/constraints` (local constraints deliberately).
