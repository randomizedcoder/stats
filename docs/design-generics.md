# Design: generic numeric types for the stats library

Branch: `generics-design` · Status: draft for review · No code yet — this
document reviews the current implementation and specifies the generics
work before anything lands.

## 1. Goals and non-goals

### Goals

1. Every statistic that can meaningfully be computed on a numeric type
   `T` is available as `T` in, `T` out: `stats.Median` on `[]uint32`
   without converting to `[]float64` first, `float32` pipelines that
   stay `float32` end to end.
2. Support the full Go numeric set: signed and unsigned integers of all
   widths, `float32`, `float64`, and named types with those underlying
   types (`type Count uint32`).
3. Zero changes to the existing float64 API: same names, same
   signatures, same behavior, same test suite. The library's users
   (and upstream, if we ever PR this back) must not have to relearn or
   re-verify anything.
4. One mental model for what happens when the exact result is not
   representable in `T`, documented once and applied uniformly.
5. Comprehensive table-driven tests per function per type, covering
   positive, negative, boundary and corner cases, in the style the
   existing suite already uses (see §5).

### Non-goals

1. Generic `Data[T]` method API (the `Float64Data` methods). Plain
   functions only in v1; a `Data[T]` type is a possible follow-up
   (§7.3).
2. Complex numbers, `big.Int`, `decimal`. The constraint set is the
   predeclared numeric types.
3. Changing any existing float64 behavior, including fixing upstream
   quirks that generics would expose (those go upstream separately).
4. SIMD or unsafe tricks to eliminate the conversion overhead of the
   delegation pattern (§3.6) — it is measured instead (§5.5).

## 2. Review of the current implementation

The package is 116 exported functions over `Float64Data`
(`[]float64` with ~40 convenience methods), one file per function
family, zero external dependencies (`go.mod` declares `go 1.27.4` —
upstream at the time of this fork declared 1.17 — and no requires;
see §3.8). Test coverage is exceptional for a stats library: NIST
StRD datasets (`nist_test.go`), scipy/mpmath reference data for every
exported function (`reference_test.go`), overflow/underflow robustness
(`robustness_test.go`), NaN propagation (`nan_test.go`), input
mutation checks (`TestInputsNotMutated`), and randomized no-panic
sweeps. The review below records what a generics port must preserve;
everything listed is load-bearing behavior, not incidental.

### 2.1 The type is the API seam

`Float64Data` is both a named slice and an interface-ish accessor set
(`Get`/`Len`/`Less`/`Swap`). Every function takes it, every helper
returns it. This is the seam the generics port replaces: functions
take `[]T` directly (§3.1).

### 2.2 Error sentinels and their identity rules

`errors.go` defines package-level sentinels. Notable: `ErrTooFew`
*matches* `ErrEmptyInput` under `errors.Is` (too-few generalizes
empty). The port must reuse these exact values so callers'
`errors.Is` checks keep working; tests assert identity, not messages
(§5.1).

### 2.3 NaN and Inf semantics are deliberate

- `Min`/`Max`/`ArgMin`/`ArgMax` scan left to right and **stop** at the
  first NaN, returning NaN (`min.go`, `max.go`, `extremes.go`).
- `Median`/`Percentile`/`Quartile`/`Rank` sort a copy first;
  `sort.Float64s` places NaN below every number, and `hasNaN` short
  circuits to a NaN result because "it has no rank"
  (`util.go`, `median.go`, `percentile.go`).
- `Correlation`/`Covariance` treat NaN as an error input via explicit
  checks; `Sigmoid`/`SoftMax` propagate it arithmetically.

For integer `T` none of this exists — there is no NaN in `uint32`.
The generic core must keep the float behavior bit-for-bit and be a
no-op branch for integers (§3.5).

### 2.4 Overflow and underflow hardening is the deepest part

This is where the library earns its keep, and a naive port throws it
away. Findings by file:

- `mean.go`: the sum can overflow while the mean cannot; resummed
  scaled by `2^-e` (`math.Ldexp`), exact powers of two.
- `variance.go` + `util.go`: `unitExponent` finds `e` so the largest
  magnitude times `2^-e` is in `[0.5, 1)`; squared deviations cannot
  overflow or underflow, and the result is scaled back with
  `math.Ldexp`. `SampleVariance` returns `ErrTooFew` for n=1 (n-1
  divisor).
- `util.go`: `logSubnormal` (amd64's assembly `math.Log` is wrong for
  subnormals) and `expLarge` (assembly `math.Exp` overflows early)
  exist because of real CPU bugs — used by `entropy.go` and
  `geometric_mean.go`.
- `percentile.go`: interpolation `(1-f)*c[k] + f*c[k+1]` when the
  delta is infinite; a 4-ulp correction in `PercentileNearestRank` so
  a rank that is exactly an integer isn't rounded up by the `float64`
  product.
- `midhinge`/`trimean` (`quartile.go`): halve-before-add when the sum
  overflows.
- `winsorize.go`/`rescale.go`/`distances.go`/`geometric_mean.go`/
  `harmonic_mean.go`: each has a specific large-magnitude fallback.

**Design consequence (§3.6):** the generic port must not reimplement
any of this. It delegates to these exact implementations.

### 2.5 Input purity

Functions never mutate inputs: `copyslice`/`sortedCopy`/
`sortedCopyDif` (`util.go`) allocate copies before sorting.
`TestInputsNotMutated` enforces it. The generic port inherits the
guarantee by delegation, and Tier 1 code must preserve it explicitly
(§3.7). `sortedCopyDif` returns the input itself when already sorted —
safe only because callers treat it read-only after; the port keeps
that invariant documented.

### 2.6 Randomness

`sample.go` uses a package-level `rand.Rand` behind `rngMu` (never the
global source, so it can't perturb user seeds — verified by
`TestRandomFunctionsLeaveGlobalSourceAlone`). A generic `Sample`
reimplements this (§3.7, Tier 1) with its own locked source; it must
not convert through `float64` because `int64`/`uint64` values above
2^53 do not round-trip exactly.

### 2.7 What already exists for integers

`Ncr` is integer-only by nature. `LoadRawData` accepts
`[]interface{}`-style kitchen-sink input and emits `Float64Data` —
reflection-based, stays float64 (§3.9).

## 3. Design

### 3.1 Package layout: a `gen` subpackage

Go has no overloading: `stats.Median(Float64Data)` and a generic
`stats.Median[T]` cannot coexist. Options:

| Option | Verdict |
| --- | --- |
| Convert the root package in place | Breaks every downstream user; `Float64Data` methods, `LoadRawData`, ~116 signatures. Rejected. |
| Root package grows `MedianG`, `MinG`, … | Pollutes the root namespace with a parallel API half-inside the old one. Rejected. |
| New subpackage `stats/gen` | Root untouched except `go.mod`. Importers opt in: `import "github.com/montanaflynn/stats/gen"` then `gen.Median(c)`. **Chosen.** |

The root package continues to declare and test the float64 API; the
`gen` package is generic-only. Nothing in the root imports `gen`
(no cycles possible in the other direction: `gen` imports `stats`).

### 3.2 Constraints, defined locally

The repo has zero dependencies; it stays that way (no
`golang.org/x/exp/constraints` — that would add a module require for
nine lines of interface). `gen/constraints.go`:

```go
package gen

// Number is every predeclared numeric type, plus named types with
// those underlying types.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Integer is every predeclared integer type, plus named types.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// Float is float32, float64, and named types with those underlying
// types. For functions whose result is inherently fractional
// (correlations, probabilities, entropies) a Float constraint keeps
// the result meaningful — see §3.4.
type Float interface {
	~float32 | ~float64
}
```

The `~` tokens are what make `type Count uint32` work; the existing
`Float64Data` API has no equivalent and requires exact `[]float64`.

### 3.3 Special values across the type set

Three helpers in `gen/values.go` keep the float64 semantics from §2.3
without type switches:

```go
// isNaN is true only for floating NaN. `v != v` is false for every
// integer (no NaN exists) and true for every float NaN, so one
// expression serves the whole Number set with no runtime dispatch.
func isNaN[T Number](v T) bool { return v != v }

// isPosInf / isNegInf: converting to float64 is exact for every Number
// type (uint64's max, 1.8e19, is far below MaxFloat64), and an
// integer can never compare beyond MaxFloat64.
func isPosInf[T Number](v T) bool { return float64(v) > math.MaxFloat64 }
func isNegInf[T Number](v T) bool { return float64(v) < -math.MaxFloat64 }
```

Integers have their own special values the float64 library never faces:
signed overflow wraps, unsigned subtraction wraps (`Range`, `Diff`).
Tier 1 handles those with the conditional-difference idiom (§3.7), not
by forbidding the types.

### 3.4 Result-domain policy: the three tiers

The central question of the whole port: a statistic's exact result is
often not representable in `T` (the median of `{1, 2}` is 1.5; the
variance of `uint8` data can be 16256.25). The design gives one
uniform, documented rule per tier — no per-function surprises.

**Tier 1 — exact or T-arithmetic (`Number`).** The result is a data
value or a T-arithmetic combination of data values. Computed entirely
in `T`. Where Go arithmetic can wrap (unsigned `Diff`, sums past the
type max), it wraps per Go semantics, documented per function. No
conversion ever happens; `Min`/`Max`/`Mode`/`PercentileNearestRank`
are exactly the values from the input.

**Tier 2 — float64 kernel, result truncated to `T` (`Number`).** The
statistic needs real-valued math (division, sqrt, log/exp), but its
result is a magnitude in the data's domain (a mean, a variance, a
percentile). Computed in `float64` (inheriting every hardening in
§2.4 by delegation, §3.6), then converted to `T` once. **Integer
instantiations round toward zero where the exact result is fractional
(Go division semantics), exactly as if the user had written
`(a+b)/2` by hand.** `float32` instantiations get the standard
compute-in-f64, round-once accuracy.

**Tier 3 — `Float` only.** The result is inherently fractional — a
correlation in `[-1, 1]`, a probability, an entropy in nats.
Truncating those to an integer destroys the value (every correlation
of integer data would be `-1`, `0` or `1`), so the constraint refuses
the instantiation at compile time.

The tier of each function, and the truncation behavior where
applicable, is in the table in §3.5. The rule to remember:
*integer types give integer statistics; if you need the fractions,
use a float type.*

### 3.5 Function-by-function classification

Legend: T1 = Tier 1 (in T, exact/wraps), T2 = Tier 2 (f64 kernel,
truncates for Integer), T3 = Tier 3 (Float only), — = not generified
(§3.9).

| Function | Tier | Notes / differences from float64 root |
| --- | --- | --- |
| `Min`, `Max`, `ArgMin`, `ArgMax` | T1 | NaN stop-scan preserved via `isNaN`; ints have no NaN so the branch is dead |
| `Sum`, `Product` | T1 | wraps at T's range, per Go semantics (documented) |
| `Mode` | T1 | returns input values exactly; empty result for all-distinct, as root |
| `Median` | T1 | odd n: exact element. even n: `lo + (hi-lo)/2` — wrap-free for unsigned, wraps only for signed spans beyond the type (documented, tested) |
| `Range`, `Diff` | T1 | conditional difference `if a >= b { a-b } else { b-a }` keeps unsigned wrap-free |
| `CumulativeSum`, `CumulativeProduct`, `CumulativeMin`, `CumulativeMax` | T1 | sums/products wrap per Go semantics |
| `MovingMin`, `MovingMax`, `MovingMedian`, `MovingSum` | T1 | windows of pure T1 ops |
| `Clip` | T1 | per-element clamp against `min, max T` (bounds are data-domain, so they are `T`, unlike root's `float64`) |
| `Winsorize` | T1 | clamps to data points |
| `PercentileNearestRank` | T1 | returns a data element exactly |
| `Sample`, `StableSample` | T1 | reimplemented over its own locked RNG (§2.6); values never convert |
| `ChebyshevDistance` | T1 | conditional difference per element, so unsigned is wrap-free |
| `Mean` | T2 | |
| `GeometricMean`, `HarmonicMean` | T2 | root's negative/zero checks port to the converted values |
| `Variance`, `PopulationVariance`, `SampleVariance` | T2 | `ErrTooFew` at n=1 preserved |
| `WeightedMean` | T2 | data and weights are both `[]T` |
| `MedianAbsoluteDeviation`, `MedianAbsoluteDeviationPopulation` | T2 | composed over the median kernel |
| `StandardDeviation`, `StandardDeviationPopulation`, `StandardDeviationSample` | T2 | |
| `SEM`, `CoefficientOfVariation`, `RMS` | T2 | |
| `Covariance`, `CovariancePopulation` | T2 | result magnitude can exceed T's range; wraps/truncates — documented |
| `Skewness`, `PopulationSkewness`, `SampleSkewness` | T2 | |
| `Kurtosis`, `PopulationKurtosis`, `SampleKurtosis` | T2 | |
| `Percentile`, `PercentileWeighted` | T2 | interpolation truncates for Integer |
| `Quartile` (returns `Quartiles[T]`), `InterQuartileRange`, `Midhinge`, `Trimean` | T2 | |
| `TrimmedMean` | T2 | |
| `EWMA`, `MovingAverage`, `MovingStdDev` | T2 | `alpha` stays `float64` (a tuning param, not data) |
| `ZScore` | T2 | z of huge-int data is fine; of small-range data truncates — documented |
| `Rank`, `PercentileOfScore`, `Histogram`, `Interp`, `PercentChange` | T2 | fractional intermediates, T-domain results/edges |
| `Rescale` | T2 | result in `[0, 1]` — for Integer that is 0 or 1; documented, kept for the `clip`-like composability |
| `EuclideanDistance`, `ManhattanDistance`, `MinkowskiDistance` | T2 | `lambda` stays `float64` |
| `Entropy` | T3 | nats, dimensionless |
| `Sigmoid`, `SoftMax` | T3 | outputs are probabilities |
| `Correlation`, `Pearson`, `Spearman`, `KendallTau`, `AutoCorrelation` | T3 | in `[-1, 1]` |
| `TTest`, `ZTest` | T3 | t/z and p-values |
| `ExpGeom`, `ProbGeom`, `VarGeom` | T3 | scalar-parametric |
| `LinearRegression`, `ExponentialRegression`, `LogarithmicRegression` | T3 | `Coordinate[T]`, `Series[T]` with `Float` |
| `Round` | T3 | decimal-place semantics |
| `Describe` | T2 | `Description[T]`, percentile func param adapted |
| `DescribePercentileFunc` | T2 | the `percentileFunc` param becomes `func([]T, float64) (T, error)` |
| `QuartileOutliers` | T2 | `Outliers[T]` |
| `Ncr` | — | already integer-typed |
| `Norm*` (20 functions) | — | parametric scalars, not data-driven (§3.9) |
| `LoadRawData` | — | reflection, float64 by definition |
| `Float64Data` methods | — | root API (§7.3 for the follow-up) |
| `StdDevP/S`, `VarP/S`, `LinReg`, `ExpReg`, `LogReg` | — | legacy aliases; only canonical names port |

Two rows above have gained a native path since this classification
was written (`design-perf.md`): `KendallTau` counts its pairs in
O(n log n) from 256 elements on, and `Describe` builds one sorted
image for all its percentiles. Both stay in their tiers — below 256
`KendallTau` delegates as before, and `Describe` reads its
percentiles with the root package's formula — and in each the oracle
is the delegated call or the root package itself, so the tier's
parity argument still holds.

That is **all 87 eligible functions** generified: 116 exported minus 20
`Norm*` (parametric scalars), minus 7 legacy aliases, minus `Ncr` and
`LoadRawData` (§3.9) leaves 87, and every one has a tier above.

### 3.6 The delegation pattern (Tier 2, Tier 3)

Tier 2/3 functions are thin generic wrappers around the root
implementations — the hardened float64 code is the kernel, used, not
copied:

```go
// gen/mean.go
package gen

// Mean gets the average of a slice of numbers. When T is an integer
// type the result rounds toward zero if the exact mean is fractional.
func Mean[T Number](input []T) (T, error) {
	f, err := stats.Mean(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
```

with two tiny helpers (`gen/convert.go`):

```go
func toF64[T Number](in []T) stats.Float64Data {
	// float64 fast path (see below)
	if f, ok := any(in).([]float64); ok {
		return f
	}
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func fromF64[T Number](in []float64) []T { /* the mirror image, fast path included */ }
```

Why this beats porting the algorithms:

1. **Every hardening in §2.4 is inherited for free**, including the
   subnormal `math.Log` workaround, the scaled variance, the
   percentile 4-ulp fix. A generic reimplementation would re-derive
   them, and every future upstream fix would have to be applied twice.
2. **Parity by construction for `T = float64`**: the fast path
   below passes the slice through with no copy, the kernel is the
   root code, converting back is a no-op. The parity oracle (§5.4)
   turns that into a test guarantee.
3. **Errors are the root sentinels**, so `errors.Is` behavior is
   identical.

**The float64 fast path (added after phase 3; see
results-phase3.md).** The original converters always copied, and
the pre-registered H4 gate (Tier 2 `gen[float64]` ≤ root + 15% at
n = 1k) failed on the scan-class delegations: `Mean` +158%,
`Variance` +58%, `StdDev` +49%, `WeightedMean` +307% at n = 1024 —
the conversion copies dominated the kernel. The lever the benchmark
design pre-registered for exactly this outcome is now pulled:
`toF64`/`fromF64` detect `T = float64` (exactly — named types with
float64 underlying type still take the copy path, since `[]MyFloat`
is not `[]float64`) and pass the slice through. Tier 2/3
`gen[float64]` then costs nothing over root, and the allocation
profile is byte-identical by construction instead of by effort.
Non-float types are unaffected: their conversion is the honest
Tier 2 cost, and H3 measures it against the manual equivalent.

**Monomorphic element loops (same phase).** The H3 scan cells
measured `gen[uint32]` +4…+19% over the manual arm for nominally
identical work. Disassembly of the acceptance binary found the
cause: generic functions are compiled per GC *shape*, not per
type, so `float64(v)` inside a `[T]` loop becomes a per-element
sign test plus a halve-convert-double sequence shared across the
whole 64-bit shape. `toF64`/`fromF64` therefore dispatch once per
call — a type switch on the slice — to monomorphic loops for every
predeclared type, and fall back to the generic loop for named
types. Conversions are correctly rounded on every path, so parity
is unchanged; only the code shape differs.

Costs, accepted and documented:

- One `O(n)` allocation per call to convert in — for non-float64
  types only, after the fast path. Benchmarked (§5.5); expected to
  be noise next to the statistic itself (the root functions already
  allocate: `sortedCopy` in `Median`, `Percentile`, `Mode`,
  `Quartile`, `Rank`, …).
- `int64`/`uint64` values above 2^53 round in the conversion. This is
  the one real precision limit and it is prominent in the package
  doc: **Tier 1 functions are exact for all types at all magnitudes;
  for Tier 2 with values above 2^53, convert to `float64` yourself and
  accept the same rounding.** (`Min`, `Max`, `Median`, `Mode`,
  `PercentileNearestRank` — the order statistics — are the ones users
  with huge ints plausibly want, and they are all Tier 1.)

### 3.7 Tier 1 implementation rules

Tier 1 is new code (the root can't be delegated to without the
float64 round trip breaking integer exactness). Rules:

1. **Never convert.** All arithmetic in `T`.
2. **Unsigned safety via conditional difference**:
   `if a >= b { return a - b } else { return b - a }` in `Range`,
   `Diff`, `ChebyshevDistance`. (Signed wrap beyond the type span
   remains, documented — it is Go's own arithmetic.)
3. **Median even-count**: `lo + (hi-lo)/2` on the sorted pair. For
   unsigned this never wraps (`hi-lo ≤ max(T)`); for signed it wraps
   only when the span exceeds the type, documented and tested as
   wrapping. Integer results round toward zero — the uniform §3.4
   rule. For floats it is the exact midpoint.
4. **Sorting**: `slices.Sort` (the go.mod floor is 1.27, §3.8). Its
   NaN behavior is documented — "NaNs are ordered before other
   values" — and matches `sort.Float64s` exactly, so no manual
   NaN partitioning is needed; the root's NaN-has-no-rank rule
   carries over unchanged. `sort.Slice` would not do: `<` is not a
   total order under NaN, so its NaN placement is unspecified.
5. **Purity**: inputs never mutated; every sort works on a copy
   (`copyslice[T]`). Verified generically (§5.4).
6. **NaN semantics float-only**: `isNaN` from §3.3 keeps the root's
   stop-at-NaN behavior for `Min`/`Max`/`ArgMin`/`ArgMax` and the
   no-rank rule for `Mode`/`Median`; dead code for integers, one
   shared implementation.

### 3.8 `go.mod` bump

Decided on this branch, ahead of the generics work: `go 1.17` →
`go 1.27.4`, matching the Nix toolchain (`nix/versions.nix` pins
`go_1_27`; the dev shell's patch, 1.27.5, satisfies the minimum,
and the system toolchain, 1.27.4, is exactly it). Consequences:

- Type parameters are unblocked (the original reason for the bump).
- **The directive now sets GODEBUG defaults for the main module**, and
  one of them bit immediately: for modules declaring `go >= 1.24`,
  `math/rand.Seed` is a no-op, which broke
  `TestRandomFunctionsLeaveGlobalSourceAlone` — not because the library
  touched the global source, but because the test's own reset
  mechanism (`rand.Seed(42)` between reads) silently stopped
  resetting. staticcheck (whose deprecation checks are gated on the
  module's language version) then flagged every remaining `Seed`
  call, so the fix suppresses nothing: `rand.Seed` is gone from the
  suite (the dead `rand.Seed(time.Now()...)` in `makeRandFloatSlice`
  never fed any randomness in), go.mod carries
  `godebug randautoseed=0` so the global stream is the deterministic
  Seed(1) sequence, and the test now aligns a local `rand.New`
  source with the global stream and verifies a library call leaves
  it exactly one step further. The directive applies only when this
  module is the main module (our test binary); consumers' own
  go.mod rules govern theirs.
- Tier 1 internals may use `slices.Sort` and the `min`/`max` builtins
  (§3.7 rule 4) — the floor question from the first draft of this
  doc is resolved by this decision.
- Upstream's Go 1.17 CI matrix leg is dropped on this fork
  (`.github/workflows/go.yml` now tests 1.27.4 + stable). If this
  is ever PR'd back upstream, the floor decision belongs to
  upstream's maintainers, not this fork.
- `GOTOOLCHAIN` handling in the Nix checks
  (`nix/lib/go-derivation.nix`) pins `local`, and the sandbox Go
  (1.27.5) is at or above the directive, so the sandbox build is
  unaffected.

### 3.9 What deliberately stays float64

- **`Norm*` (20 functions)** — parametric distributions over scalars
  (`NormPdf(x, loc, scale)`), not slice statistics. Generifying adds
  no data-type flexibility that matters, and the scipy-parity tests
  are float64-shaped.
- **`LoadRawData`** — reflection over arbitrary interfaces; its output
  type *is* `Float64Data`.
- **Legacy aliases** — `StdDevP`, `VarP`, `LinReg`, etc. Canonical
  names only in `gen`; aliases stay a float64-compat surface.
- **`Float64Data` methods** — the generic `Data[T]` question is
  deferred (§7.3).

## 4. Implementation plan

The authoritative ordering, per-work-package gates and the dave-m5
arm64 benchmark track now live in `docs/implementation-plan.md`, with
live status in `docs/implementation-progress.md`. The phase structure
this document defined is preserved there as work packages
(WP1–WP7 ≈ phases 1–5 plus the benchmark infrastructure and
case-study work the benchmark design added):

| Phase | Content | Deliverables |
| --- | --- | --- |
| 0 | This branch | flake.nix + nix/ (done), this design doc |
| 1 | Skeleton | `gen/constraints.go`, `gen/values.go`, `gen/convert.go` (`go.mod` bump done, §3.8), Tier 1 core: `Min`, `Max`, `ArgMin`, `ArgMax`, `Sum`, `Mode`, `Median` + tests + parity oracle |
| 2 | Tier 1 rest | order stats (`PercentileNearestRank`), cumulative/moving families, `Range`/`Diff`, `Clip`, `Winsorize`, `Sample`/`StableSample`, `ChebyshevDistance` |
| 3 | Tier 2 | delegation wrappers, `Quartiles[T]`/`Outliers[T]`/`Description[T]` structs |
| 4 | Tier 3 | Float-only set, `Coordinate[T]`/`Series[T]` |
| 5 | Polish | README table, `gen` package doc, benchmarks, Nix check wiring stays as-is (go-test already covers `./...`) |

Estimated new code: ~600 lines of implementation, ~2500 lines of
tests.

## 5. Test plan

The user requirement, verbatim: table-driven unit tests with positive,
negative, boundary, and corner cases; each row has a `description` and
an `expected` outcome. The existing suite's conventions
(`mean_test.go` etc.) are the style guide; the generics add two
dimensions the root tests don't have: the type axis and the
truncation/rounding expectations.

### 5.1 Table structure

One canonical table per function, defined in `float64` terms (the
neutral description language), instantiated across the type matrix:

```go
// gen/median_test.go
type medianCase struct {
	description string
	input       []float64
	expected    float64 // exact float64 result
	expectedErr error  // nil, or a root sentinel; asserted with errors.Is
	floatOnly   bool   // NaN/Inf rows: skipped for Integer types
	skipTypes   []reflect.Kind // per-case opt-outs, e.g. int8 overflow rows
}

var medianTests = []medianCase{
	// positive
	{description: "odd count, unsorted", input: []float64{5, 1, 3}, expected: 3},
	{description: "even count, fractional midpoint", input: []float64{1, 2}, expected: 1.5},
	// negative
	{description: "empty input errors", input: []float64{}, expectedErr: stats.ErrEmptyInput},
	// boundary
	{description: "single element is its own median", input: []float64{42}, expected: 42},
	{description: "max uint32 pair truncates to midpoint", input: []float64{0, 4294967295}, expected: 2147483647.5, skipTypes: []reflect.Kind{Float32}},
	// corner
	{description: "NaN input yields NaN", input: []float64{1, math.NaN(), 3}, expected: math.NaN(), floatOnly: true},
}
```

The runner instantiates the table per type with the type's expectation
rule (§5.2), so each row is written once but executed for every
supported type — a row failing for `uint32` reports
`Median/uint32/even_count_fractional_midpoint` with its
`description` in the failure line.

### 5.2 The type matrix

```go
func TestMedian(t *testing.T) {
	run[uint8](t, medianTests, exactOrTruncated)
	run[uint16](t, medianTests, exactOrTruncated)
	run[uint32](t, medianTests, exactOrTruncated)   // the motivating case
	run[uint64](t, medianTests, exactOrTruncated)
	run[int8](t, medianTests, exactOrTruncated)
	run[int16](t, medianTests, exactOrTruncated)
	run[int32](t, medianTests, exactOrTruncated)
	run[int64](t, medianTests, exactOrTruncated)
	run[int](t, medianTests, exactOrTruncated)
	run[uint](t, medianTests, exactOrTruncated)
	run[float32](t, medianTests, rounded)
	run[float64](t, medianTests, exact)
}
```

Expectation rules:

- `exact` (float64): bitwise equality, except rows that assert
  near-equality by construction (kernel differences would be bugs —
  Tier 2 delegates to the root, so float64 must match to the bit).
- `rounded` (float32): `float64(got)` within 2 ulps of `expected`
  converted to float32 — the kernel rounds once (§3.4).
- `exactOrTruncated` (integers): `float64(got) ==
  math.Trunc(expected)` (round toward zero, the uniform rule), with
  per-case `skipTypes` for rows whose input or result cannot be
  represented in a narrow type.

Narrow-type rows are where boundary coverage concentrates
(`int8{-128, 127}`, `uint8{255, 0}`, max/min pairs at every width).
Rows specific to one type — e.g. `uint8` mean of `{200, 100}`
truncating 150 → 150 — are added per function as needed; the rule is
every row must name a *class* of behavior, not a magic number without
a reason.

### 5.3 Case taxonomy (what every table must contain)

Checked per function during review; the four classes from the
requirement:

| Class | What it means here | Examples |
| --- | --- | --- |
| Positive | the statistic's happy path, distinct shapes | odd/even n, sorted/unsorted, duplicates, all-equal, negative values (signed/float), typical magnitudes |
| Negative | invalid input → sentinel error, via `errors.Is` | empty slice → `ErrEmptyInput`; length mismatch → `ErrSize`; percent out of range or NaN → `ErrBounds`; negative values where the statistic forbids them → `ErrNegative`; zeros → `ErrZero`; n=1 sample variance → `ErrTooFew` (which `errors.Is` `ErrEmptyInput` too — assert both) |
| Boundary | the edges of valid input | n=1, n=2; type min/max values; ±0; smallest normal and subnormal floats; percent exactly 0/100; alpha exactly 0/1 (EWMA); window 1, n, n+1; values straddling 2^53 for int64/uint64 |
| Corner | semantics, not ranges | NaN stop-scan order (a NaN *before* the min matters for `Min`); ±Inf endpoints; unsigned wraparound cases (proving the conditional-difference fix); input not mutated (deep-compare before/after); returned slices share no backing array with the input; integer truncation rows (`{1,2}` → 1 for Integer, 1.5 for Float); the `Mode` all-distinct empty-result |

Two cross-cutting generic tests (not tables) run every function over
every type:

- `TestInputsNotMutated[T]` — the §2.5 guarantee, mechanically applied
  to all `gen` functions with a shared corpus.
- `TestNoSharedBacking[T]` — returned slices are never aliases of the
  input (`TestMovingWindowOneCopiesInput` in root is the precedent).

### 5.4 Parity oracle (Tier 2/3 correctness)

For every Tier 2/3 function, on every input corpus entry:

```
gen.Fn[float64](input) == stats.Fn(input)     // bitwise
```

Corpus: every dataset in `testdata/` (the scipy reference inputs),
every NIST StRD array, the robustness extreme-magnitude cases, plus a
seeded random corpus (lengths 0–64, values spanning each type's
range, inserted NaNs/Infs for floats). Any bitwise difference is a
wrapper bug — the delegation pattern makes them impossible by
construction, and this test proves it stays that way. This is the
generics port of the root's `reference_test.go` philosophy: the root
suite is the oracle.

For Tier 1, the oracle is inverted: for `T = float64` the generic
implementation must agree with the root *including* NaN placement
rules (that is the §3.7 rule 4 acceptance test); for integer types,
expected values are hand-computed in the tables (§5.1) plus the
truncation rule for anything that reaches `float64` kernels.

### 5.5 Benchmarks

The full benchmark design — hypotheses, acceptance criteria, arms,
datasets, methodology and reporting — is `docs/design-benchmarks.md`
(companion to this document). Summary of what it establishes:

- **Four arms per statistic**: root float64 (arm N, upstream's
  benchmarks untouched), generic across the type matrix (arm G), the
  manual convert-call-convert pipeline users write today (arm M),
  and a pre-converted exploratory arm (arm P) for the cache-effect
  question.
- **Acceptance-gated hypotheses**: Tier 1 `[T]` must beat the manual
  pipeline (H1) and allocate nothing (H5); Tier 1 `[float64]` and
  Tier 2 `[any T]` must match root/manual within noise (H2, H3);
  the Tier 2 `[float64]` conversion copy is quantified, not hidden
  (H4, with a known identity fast-path lever if it exceeds the
  criterion).
- **Measured theory, not folklore**: the zero-overhead of arithmetic
  on type parameters was verified on this toolchain (per-type
  stencils with direct machine ops, `go tool nm` evidence) and gets a
  permanent regression-guard micro-suite (H6).
- Allocation counts asserted via `testing.AllocsPerRun` smoke tests,
  so a future edit can't silently add per-element allocations to a
  Tier 1 loop.

### 5.6 What runs where

All of it is plain `go test` in the `gen` package, so the existing
Nix checks pick it up unchanged: `checks.go-test` (`go test ./...`),
`checks.go-race` (Tier 1's `Sample` mutex — the one place with
mutable state — gets exercised), `checks.go-vet`, `checks.gofmt`,
`checks.golangci-lint`. No new nix targets needed in phase 1–5.

## 6. Risks and mitigations

| Risk | Mitigation |
| --- | --- |
| Tier 2 truncation surprises users | Uniform documented rule (§3.4), package doc up front, `Rescale`/`ZScore` carry explicit notes; compile-time Float-only for the truly fractional (Tier 3) |
| int64/uint64 > 2^53 precision loss in kernels | Documented (§3.6); Tier 1 covers the exactness-sensitive order statistics; parity corpus includes straddling values |
| Generic sort NaN semantics diverge from `sort.Float64s` | Partition-first rule (§3.7.4); float64 parity oracle covers it |
| Drift between `gen` and root implementations | Delegation means no algorithm is duplicated; Tier 1 is ~200 lines of trivial code fully pinned by parity + tables |
| Upstream churn during the port | Phases are independent PRs; root untouched except `go.mod` |
| Test matrix explosion (functions × 12 types) | Tables written once (§5.1), runner instantiates; CI cost measured in phase 1 and trimmed with `skipTypes` where a row is redundant |

## 7. Open questions

1. **Package name**: `gen` (short, idiomatic) vs `generic` vs
   `gstats`. This doc assumes `gen`.
2. **Truncation rule**: round toward zero (assumed, Go-native) vs
   round half away from zero for Tier 2 integer medians only. The
   latter matches human expectation for `{1,2}` → 2 but breaks the
   one-rule model.
4. **`Data[T]` method API**: a generic named slice with the ~40
   methods. Deferred; decide after the function API settles.
5. **Upstream PR**: whether to offer this back to
   `montanaflynn/stats` once proven. The `gen` subpackage layout was
   chosen partly because it is upstreamable as-is.
