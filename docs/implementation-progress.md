# Implementation progress

Branch: `generics-design` · Plan: `docs/implementation-plan.md` ·
Updated: 2026-12-28

How this file is used:

- Every completed task below links its evidence (commit, results
  file, or check run). A task without evidence is not done.
- Every work package's completion gets a dated log entry in the
  Decisions & deviations section — including the boring "went to
  plan" ones, so an absence of notes is meaningful.
- Benchmark verdicts (H1–H7) are only recorded here after both
  environments' results are in `docs/bench/results-*.md`.
- Machine names: `l` = x86_64-linux (Threadripper PRO 3945WX);
  `dave-m5` = aarch64-darwin (Apple Silicon T6050).

## Status snapshot

| WP | Deliverable | Status | Commit / evidence |
| --- | --- | --- | --- |
| WP0 | Prerequisites | **Done** | `1bd317b`, `503be13`, `0f5d49c`, `453de9f` |
| WP1 | `gen` skeleton | **Done** | `c3a9751` |
| WP2 | Infra + nix apps + aarch64-darwin + m5 track | **Done** | `04df12e` (shared commit with WP3: harness only fully exercised once real functions exist) |
| WP3 | Tier 1 core + tables + oracle + suite 1 | **Done** | functions + tests + benchmarks (`04df12e`); phase-1 acceptance both machines, verdicts in `docs/bench/results-phase1.md` |
| WP4 | Tier 1 remainder + suite 2 | **Code done** — tests green (incl. race); acceptance runs + `results-phase2.md` with phase-1 | pending benchmark window |
| WP5 | Tier 2 + suite 3 | **Code done** — tables, parity oracle (green on first run), 2^53 rows, suite 3; acceptance + `results-phase3.md` pending | `39da4cf`, `4562bdb` |
| WP6 | Tier 3 + suite 4 | **Done and verified** (vet/tests/race/lint/flake-check green on x86; arm64 verified mid-run): commit pending below | — |
| WP7 | Case study + polish | Benchmarks + examples + README + upstream-PR checklist written; matrix run + docs regeneration + PR assembly pending | — |

## Hypothesis scoreboard

Verdicts per `docs/design-benchmarks.md` §3. Empty until WP3 lands.

| # | Hypothesis | Verdict | Evidence |
| --- | --- | --- | --- |
| H1 | Tier 1 `[T]` beats manual pipeline | **PASS** (stretch 2× missed on `Mode/8/random`) | results-phase1.md |
| H2 | Tier 1 `[float64]` matches root | **PASS** (allocs byte-identical; one l anomaly disclosed) | results-phase1.md |
| H3 | Tier 2 `[T]` matches manual | — | — |
| H4 | Tier 2 `[float64]` ≤ root + 15% | — | — |
| H5 | Tier 1 zero allocations | **PASS** for scans (0/2400); sort-bound amended to root's exact profile | results-phase1.md |
| H6 | Stencil/dictionary overhead invisible | **PASS on m5** (±0.2%); l inconclusive (interference, disclosed) | results-phase1.md |
| H7 | Cache effect at n=1M (exploratory) | **CONFIRMED on m5** (−20%/−23%, half the bytes); l noise-tied | results-phase1.md |

## Work package detail

### WP0 — prerequisites (complete)

- [x] `flake.nix` + `nix/` modular scaffolding; `nix flake check`
      green (go-test, go-race, go-vet, gofmt, golangci-lint, nix-fmt)
      — `1bd317b`
- [x] Design review + generics design for all 87 eligible functions
      — `503be13`
- [x] go.mod `go 1.27.4` + `godebug randautoseed=0`; test suite
      fixed off `rand.Seed` (no-op since Go 1.24); CI matrix leg
      1.17 → 1.27.4 — `0f5d49c`
- [x] Benchmark design (arms, H1–H7, methodology) — `453de9f`

### WP1 — `gen` skeleton (complete)

- [x] `gen/constraints.go` — `Number`, `Integer`, `Float` with `~`
      approximations (named-type support pinned by
      `TestNamedTypeInstantiations`)
- [x] `gen/values.go` — `isNaN` (`v != v`), `isPosInf`/`isNegInf`
      (float64 conversion); integer extremes proven non-infinite
      (`TestIsInfIntegerBounds`)
- [x] `gen/convert.go` — `toF64`/`fromF64`; the toward-zero
      truncation rule pinned by `TestFromF64Truncation`, float32
      single-rounding by `TestConvertFloat32SingleRounding`
- [x] `gen/doc.go` — package doc: tier model, truncation rule, 2^53
      limit, error semantics (zero value on error vs root's NaN —
      documented deviation, callers must check err)
- [x] vet/gofmt/golangci-lint/go-test green (`nix build
      .#checks.x86_64-linux.{golangci-lint,go-test}`); no public
      functions yet

### WP2 — infrastructure (done)

- [x] `gen/benchdata_test.go` datasets — full 4×5 grid builder, seeded
      per cell so every arm sees identical data
- [x] `gen/benchmark_sink_test.go` — sink + AST checker copied verbatim
      from root; enforces internal (micro) and external benchmarks alike
- [x] Arm runner helpers (`benchScalar`/`benchIndex`/`benchSlice`,
      `manualScalar`, `runRoot/…/runPreconv`) with setup-time error
      validation so no arm silently times the error path
- [x] Micro suite (H6 guard): `BenchmarkMicroConvertTo/From`, `Sort`,
      `Diff`, `IsNaN`, `Loop`
- [x] `assertNoAlloc` harness + `TestGenTier1AllocFree` (six types ×
      five sizes) + exact-count pins for Median/Mode
- [x] Nix apps `bench-gen-smoke`, `bench-gen`, `sync-m5`, `bench-m5`
      (nix/apps.nix); raw runs land in `docs/bench/runs/` (gitignored)
- [x] Flake `aarch64-darwin` added; `go-race` is now Linux-only via
      `lib.optionalAttrs` (pkgs.gcc is not in the darwin stdenv)
- [x] First `nix flake check` on dave-m5 — aarch64-darwin green; x86_64-linux green on hp5 (2026-12-29 22:24, all checks passed)

### WP3 — Tier 1 core (in progress)

- [x] `Min`, `Max`, `ArgMin`, `ArgMax`, `Sum`, `Mode`, `Median` in
      `gen/` — faithful ports; NaN stop-scan, first-tie, run-tracking
      and error sentinels byte-identical to root
- [x] `midpoint`: float path bitwise-matches root's even-length Median
      (finite `(lo+hi)/2`, overflow `lo/2+hi/2` — exactly its Frexp/Ldexp
      rescale); integer path truncates toward zero in overflow-free
      forms, verified at int64/uint64 extremes
- [x] Table-driven tests, 8-type matrix, all four case classes;
      `floatOnly`/`signedOnly` row flags handle type-representability
- [x] Parity oracle over a 60-input corpus (NaNs, infinities,
      MaxFloat64 pairs, -0, seeded randoms, sorted/reversed) — bitwise
      `gen.Fn[float64] == stats.Fn`, sentinel-identical errors
- [x] Purity: inputs never modified; Mode results never alias input
      (stricter than root, which aliases for single-value inputs —
      documented deviation on the function)
- [x] Suite-1 benchmarks, arms N/G/M/P per design §7 naming
- [x] Acceptance run on `l` + dave-m5 (+ hp5, the clean x86 column); `docs/bench/results-phase1.md` complete
- [x] H1, H2, H5 verdicts recorded in the scoreboard

### WP4 — Tier 1 remainder (code done, benchmarks pending)

- [x] All 17 functions: `PercentileNearestRank`, `CumulativeSum`,
      `CumulativeProduct`, `CumulativeMin`, `CumulativeMax`, `MovingMin`,
      `MovingMax`, `MovingMedian`, `MovingSum`, `Range`, `Diff`, `Clip`,
      `Winsorize`, `Sample`, `StableSample`, `ChebyshevDistance`,
      `Product`
- [x] `Sample`/`StableSample` own locked RNG (`genRng` + `genRngMu`,
      wall-clock seed like root); uint64-above-2^53 membership test
      proves no float64 conversion; global-source isolation mirrored
      from root's `TestRandomFunctionsLeaveGlobalSourceAlone`
- [x] Tables + parity oracle coverage for each (paired-input and
      parameter variations: windows 1/2/3/5, percents, clip bounds,
      winsorize fractions); window boundary rows (1, n, n+1, 0,
      negative, empty)
- [x] Purity (all 17 never modify input) + alloc pins
- [x] Suite-2 benchmarks (reduced matrix {f64,u32,i64} + root +
      manual; elementwise/sortbound/moving size classes)
- [x] Acceptance run + `results-phase2.md` — done on all three machines (Chebyshev breach found, fixed, re-verified)
      2026-12-28 phase-1 runs predate WP4; the next acceptance run
      (with WP5's suite 3) covers both suites

#### WP4 deviations from the design one-liners

- `Diff` is a faithful `input[i] - input[i-1]` port, so unsigned
  wraps per Go semantics instead of the design table's conditional
  difference — the conditional form would break signed parity
  (`|a-b|` ≠ `a-b`). The conditional-difference idiom lives in
  `ChebyshevDistance` and `Range`, where it is exactly right.
- `PercentileNearestRank`'s 4-ulp ordinal-rank correction ported
  verbatim; the rank math is float64 (parameter arithmetic, not data
  conversion).

### WP5 — Tier 2 (code complete; acceptance pending)

- [x] Delegation wrappers for all Tier 2 functions: mean family
      (Mean/GeometricMean/HarmonicMean/WeightedMean), variance
      family (Variance/Population/Sample/Covariance×2), moment
      family (Skewness×3, Kurtosis×3), deviation family
      (StandardDeviation×3, SEM, CoV, RMS, MAD×2), percentiles
      (Percentile, PercentileWeighted, PercentileOfScore,
      TrimmedMean), quartiles (Quartile + IQR/Midhinge/Trimean),
      EWMA/MovingAverage/MovingStdDev, ZScore, Rank, Histogram,
      Interp, Rescale, PercentChange, distances
      (Euclidean/Manhattan/Minkowski), Describe/
      DescribePercentileFunc, QuartileOutliers
- [x] Generic structs `Quartiles[T]`, `Outliers[T]`,
      `Description[T]` (+ exported `DescriptionPercentile[T]`, which
      root keeps unexported — it is part of gen's public field set)
- [x] Scalar params keep root types (`percent`, `alpha`, `lambda`
      float64); `PercentileOfScore`'s score is data-domain T;
      `Clip` bounds are T (WP4)
- [x] Tables (`functions3_test.go`): exact hand-derived rows only
      where float64 arithmetic makes them exact; error and
      boundary rows everywhere; transcendentals pinned by parity
- [x] Parity oracle (`parity3_test.go`) over the Tier 1 corner
      corpus — passed on first run, as delegation predicts
- [x] 2^53 straddling rows (`TestTier2Float64Limit`)
- [x] Suite-3 benchmarks (`bench3_test.go`): 11 families, arms N/G/M
- [x] Acceptance run + `results-phase3.md` with the H3 verdict — done on all three machines (H3 PASS post-fix; H4 FAILED pre-lever, PASSES post-lever)
      and the H4 quantification — lever decision if H4 exceeds the
      gate

### WP6 — Tier 3 (verified on both machines; committed)

- [x] Float-only set: `Entropy`, `Sigmoid`, `SoftMax`,
      `Correlation`/`Pearson`/`Spearman`/`KendallTau`,
      `AutoCorrelation`, `TTest`, `ZTest`, `ExpGeom`/`ProbGeom`/
      `VarGeom`, `Round`, regression family with
      `Coordinate[T]`/`Series[T]` (all `[T Float]`)
- [x] Data-domain params are T (`TTest`/`ZTest` population mean and
      stddev, geometric p, `Round` input); tuning params stay int
      (`lags`, `places`, geometric a/b)
- [x] Compile-rejection test (`compile_rejection_test.go`): builds
      one Integer-instantiation snippet per function in a throwaway
      module and requires `go build` to fail with a constraint error
      (hardened with `-buildvcs=false`: a stray broken `/tmp/.git`
      aborted VCS stamping before the constraint error was reached)
- [x] Tables (float types only) + parity oracle (`parity4_test.go`)
- [x] Suite-4 benchmarks: correlation cluster, entropy,
      sigmoid/softmax, KendallTau, AutoCorrelation, LinearRegression
- [x] Verified on dave-m5 (arm64: vet, tests, compile-rejection)
      mid-`l`-run (CPU-light rule), then fully on `l` (x86): vet,
      tests, race, gofmt, golangci-lint, `nix flake check
      --all-systems` — all green
- [x] Acceptance run + `results-phase4.md` — m5, clean `l`, and hp5 (the clean
      x86 column); all sections complete, nothing pending
      follow)

#### WP6 notes

- The p-value paths (`TTest` at t=0 through the incomplete beta)
      are parity-pinned, not table-pinned: their bits are not
      hand-derivable.
- Root's `ExpGeom`/`VarGeom` return `ErrNegative` for p>1 too —
      kept verbatim by delegation (parity oracle pins it).

### WP7 — case study and polish (not started)

- [x] Suite-6 case study; full matrix report; compile-time note — done (all three machines)
- [x] README/DOCUMENTATION + `gen` examples — README and `gen` examples done; `DOCUMENTATION.md` deliberately not regenerated (decision log)
- [x] Upstream-PR checklist — complete (`docs/upstream-pr.md` §5 classification, `docs/pr-description.md`); what remains is the maintainer's push and the PR itself

## dave-m5 runbook

Sync and run procedure per implementation-plan §2. Record every
benchmark session here — machine, date, load, what ran — so results
files can be traced to conditions.

| Date | What ran | Load (uptime) | Result artifact |
| --- | --- | --- | --- |
| 2026-12-28 | Repo synced by hand (rsync, pre-WP2) — not a benchmark run | — | — |
| 2026-12-28 19:57–21:34 | Suite-1 acceptance (Tier 1 core + micro), count=10, `l` | **load 14.88 at start (15-min 17.01)** — not idle, see `load-audit.md` | `docs/bench/runs/20261228-1957-l` |
| 2026-12-28 19:59–21:3x | Suite-1 acceptance (Tier 1 core + micro), count=10, dave-m5 | load 5.29 falling (2.81/5m) — disclosed in results | `docs/bench/runs/20261228-1959-dave-m5` |
| 2026-12-28 22:04–00:29 | Suites 1+2+3 acceptance, count=10, `l` (binary predates suites 4–6) — PASS | **load 35.90 at start (15-min 37.27)** — heavily loaded, see `load-audit.md` | `docs/bench/runs/20261228-2204-l` |
| 2026-12-28 22:46–07:33 | Suites 1+2+3+4, matrix, case study, count=10, dave-m5 — PASS | load 2.62 falling | `docs/bench/runs/20261228-2246-dave-m5` |

## Decisions & deviations log

| Date | WP | Entry |
| --- | --- | --- |
| 2026-12-28 | WP0 | go.mod bump chose 1.27.4 over the dev shell's 1.27.5 — floor works on both `l`'s system toolchain (1.27.4) and the dev shell (1.27.5); recorded in design-generics §3.8 |
| 2026-12-28 | WP0 | `TestRandomFunctionsLeaveGlobalSourceAlone` rewritten off `rand.Seed` (no-op since Go 1.24) — `godebug randautoseed=0` + local-source alignment; the alternative `randseednop=0` pin was rejected because it preserves deprecated behavior the linter correctly flags |
| 2026-12-28 | WP0 | dave-m5 is an MDM work Mac: benchmark runs are opportunistic, load is disclosed in results, and CI arm64 stays the fallback when the machine is busy |
| 2026-12-28 | WP1 | Skeleton landed (`c3a9751`); zero public functions, helpers fully tested. One documented deviation: on error the gen API returns T's zero value where root returns NaN — callers must check err either way; stated in the package doc |
| 2026-12-28 | WP2+WP3 | One commit for both: the arm-runner/bench harness has no consumer until functions exist, and golangci's `unused` correctly fails a harness-only tree. Fixed rather than suppressed |
| 2026-12-28 | WP3 | `gen.Mode` never aliases its input; root's Mode returns the input itself for single-value inputs. Documented deviation on the function; parity oracle is value-based so it stays green |
| 2026-12-28 | WP3 | Root's Mode has `make([]float64, 5)` — five zero slots never returned, but the all-distinct path's final append grows past cap 5 and reallocs (one wasted alloc per call). gen keeps it verbatim so float64 parity includes the allocation profile; root-side `make(0, 5)` fix is a candidate upstream PR, noted for WP7 |
| 2026-12-28 | WP3 | `midpoint` dispatch: NaN probe (`T(math.NaN()) != itself` — only floats hold self-unequal values, covers named types, folded per stencil) into widened plain kernels (float64/int64/uint64). A constrained-helper design (`floatMidpoint[T Float]`) does not compile from a `[T Number]` caller; widened kernels also make float32 exact: two float32s sum exactly in float64 |
| 2026-12-28 | WP2 | Benchmark matrix keeps all four pre-registered sizes (8/1024/131072/1048576) — no cherry-picking after seeing results; acceptance run ≈ 1 h per machine at count=10 |
| 2026-12-28 | WP4 | `Diff` deviates from the design table's conditional-difference one-liner: faithful signed subtraction (unsigned wraps per Go semantics, documented) because the conditional form would return |a−b| and break root parity. The idiom is used in `ChebyshevDistance`/`Range` where it is semantically exact |
| 2026-12-28 | WP4 | Parity oracle treats two NaNs as equal (payloads are not contractual; hardware Inf−Inf NaN differs from `math.Abs`-cleared NaN by sign bit only) — stays bitwise-strict for everything else |
| 2026-12-28 | WP4 | Suite-2 benchmarks use a reduced type matrix ({float64, uint32, int64} + root + manual arms); full-matrix type claims rest on suite 1. Documented in bench2_test.go |
| 2026-12-28 | WP5 | `Describe` computes its summary stats through the gen wrappers, not the root kernel directly: on error paths (e.g. empty input with allowNaN) the T fields hold zeros where root holds NaN — the package-wide zero-value-on-error deviation, applied consistently |
| 2026-12-28 | WP5 | `DescribePercentileFunc`'s callback receives the original T-domain data, not the converted float64 kernel input — the honest generic semantics; root's float64 `Percentile` callback and gen's `[float64]` still agree bitwise (parity-tested) |
| 2026-12-28 | WP5 | `PercentileOfScore`'s score is T (data-domain), unlike `alpha`/`percent`/`lambda` which stay float64 tuning parameters — matches `Clip`'s bounds being T |
| 2026-12-28 | WP5 | Tier 2 tables avoid exact-value rows whose float64 intermediates are not hand-derivable (Welford covariance, `exp(mean(ln))` geometric mean, compensated RMS of arbitrary data): those values are pinned by the parity oracle instead — tables assert errors, boundaries, and exactly-derivable rows |
| 2026-12-28 | WP5 | `Description[T].String` widens fields to float64 before `%f` formatting (the verb is undefined for integers); float-T output stays byte-identical to root's |
| 2026-12-28 | WP3 | Phase-1 verdicts recorded in `docs/bench/results-phase1.md`: H1 PASS (stretch 2× missed on `Mode/8/random`, 1.44× — fixed map cost dominates at n=8), H2 PASS (allocs byte-identical), H6 PASS on m5 (±0.2%), H7 confirmed on m5 (−20%/−23% at 1M, half the bytes). H5 amended: "0 allocs" literally pre-registered for Median/Mode is unachievable without mutating input — binding criterion is zero for scans (0/2400 rows) + root's exact profile for sort-bound |
| 2026-12-28 | WP3 | l phase-1 run interference disclosed: short compile/test commands ran during the acceptance window; the noisy cells (`Median/random` 131k/1M, `Min/131k`, micro loop) are flagged in results-phase1.md and rest on m5's clean run; affected cells re-run in the next acceptance pass |
| 2026-12-28 | WP6 | First dave-m5 phase-2+3 attempt aborted in seconds: `TestSampleUint64ExactValues`'s float64-roundtrip canary used MaxUint64, which saturates back to itself on arm64 (`FCVTZU`) — the canary now uses `(1<<61)+1` (rounds down to 2^61 on every arch); MaxUint64 stays in the drawn data. Bench app hardened: `go test ./gen/` gate before the 2-hour run, `-test.run '^$'` on the benchmark binary so unit tests don't abort mid-run |
| 2026-12-28 | WP6 | WP6 verification ran on dave-m5 while `l` was mid-acceptance (CPU-light rule): found and fixed `len` on an `any`-constrained helper (typed `benchSeries[T gen.Float]`), untyped-nil regression snippets failing type inference (`gen.Series[int]{{}}`), `ExpGeom(2)` inferring T=int (now `2.0`), an impossible Correlation table row (comparing data with itself), and a wrong hand-computed Round expectation (2.675×100 rounds back to exactly 267.5 — 2.68, and float32 honestly disagrees, now pinned as a bespoke assertion) |
| 2026-12-28 | WP6 | Sink checker extended (not suppressed) to unwrap generic helper instantiations: `runType[int](...)` is an `*ast.IndexExpr`, which the plain `*ast.Ident` case missed — matrix benchmarks were falsely flagged |
| 2026-12-28 | WP7 | Suite-6 case study and the one-time 12-type matrix are benchmark files in the recurring binary, but the matrix runs once for the record (default six-type matrix carries ongoing claims). m5's in-flight run includes both; `l`'s binary predates them — phase-4/matrix data comes from m5 with the l replication to follow |
| 2026-12-29 | WP5/6 | H4 gate FAILED pre-lever on `l` (scan-class Tier 2 `gen[float64]` +44…+466% vs root: the two conversion copies dominate the kernel; sort-bound delegations pass at +1…+6%). Pre-registered lever pulled: float64 fast path in `toF64`/`fromF64` (design-generics §3.6 amended). Pinned by `TestFastPathIdentity` + `TestFastPathZeroAlloc`; affected cells re-run post-fix |
| 2026-12-29 | WP5/6 | H3 scan-class gap root-caused by disassembling the acceptance binary: generic code is compiled per GC shape, so `float64(v)` in a `[T]` loop is a per-element sign test + halve-convert-double. Fix: `toF64`/`fromF64` dispatch once per call to monomorphic per-type loops (named types fall back to the generic loop). Same conversion values on every path — parity unchanged |
| 2026-12-29 | WP5/6 | H3 two-arg cells (Covariance +18%, WeightedMean +72%) are structural: the manual arm converts once and exploits the benchmark's data==weights aliasing; `gen` converts both arguments by contract. Disclosed in results-phase3, not counted as a regression |
| 2026-12-29 | WP4 | ChebyshevDistance `gen[float64]` +28…+174% vs root on `l` (p=0.000): the wraparound-safe conditional subtraction costs a compare+select per element over root's `math.Abs`. Follow-up filed (hoisted float path); waits on m5's arm64 column before deciding |
| 2026-12-29 | WP4/7 | Chebyshev fix implemented and verified (`638d9bc`): floats take a widened `math.Abs` loop (hoisted `isFloatType[T]()` — the difference of two float32s is exact in float64, no values move); integers keep the wraparound-safe conditional. Post-fix m5 (`runs/20261229-0940-dave-m5`): noise-tied at every size. Verdicts for phases 2/4 and the matrix re-run recorded (`dd81f35`) |
| 2026-12-29 | WP4/7 | LinearRegression +44% is structural, not fixable inside the contract: `gen.Series` and `stats.Series` are distinct named types over distinct named element structs, so each conversion is a mandatory field-wise copy, twice. First fix attempt was inert (the switch cased on `[]Coordinate[float64]`, which never matches a `Series[float64]` dynamic type) — caught by CI's 100%-coverage gate, fixed, re-measured: +44.6%, within noise of the inert version, confirming copies dominate. Disclosed as the delegation boundary |
| 2026-12-29 | WP7 | CI's `check-coverage.sh` requires every statement covered — gen was at 88.3%. Table-driven conversion tests now cover all twelve monomorphic loops both directions, the named-type fallbacks, and the moving families' empty-input paths: gen at 100.0% (`4b3615a`) |

| 2026-12-29 | WP7 | Compile-time note measured on m5 (cold GOCACHE, 3 runs): gen adds ~0.12 s (~9%) to a cold fork build; a downstream app importing gen with one instantiation ties root-only (both compile the same root chain). DOCUMENTATION.md left untouched — godoc2md no longer ships in x/pkgsite and the fork changes no root doc comments (`results-compile.md`) |
| 2026-12-29 | WP7 | Upstream PR file classification recorded: root production code has a zero diff; the PR carries gen/ + go.mod floor + the two justified root-test rewrites + the two-line CI version bump. Coverage gate + arm64 matrix are upstream's own CI — gen at 100% is a PR requirement, now met. `Mode` alloc fix stays a separate small PR |
| 2026-12-29 | WP7 | l post-fix pass queued: when the phase-4 run reports PASS, `bench-gen-s3` → `bench-gen-t3fix` → `bench-gen-matrix` run sequentially (`/tmp/queue-l-postfix.sh`) |

| 2026-12-29 | WP7 | `Mode` `make(0, 5)` follow-up investigated and closed as a no-op: identical values on 9 probe inputs (including 6- and 7-mode cases growing past cap 5) and identical allocations (3.0 allocs/op both variants, `testing.AllocsPerRun`). The earlier "one wasted alloc" claim was wrong — the first mode write is always the `append(mode[:0], …)` reset, so the len-5 zeros never leak and growth reallocs identically. No upstream PR; upstream-pr.md corrected |

| 2026-12-29 | WP0 | `nix flake check` on dave-m5 (aarch64-darwin column): all checks green — go-test, go-vet, go-race, gofmt, golangci-lint, nix-fmt. The `--all-systems` x86_64-linux rows cancel on darwin (no emulation); that column is validated natively on `l`. Re-verification of `l` queued after tonight's benchmark passes |
| 2026-12-29 | WP7 | PR description drafted (`docs/pr-description.md`) with the case-study table, final scoreboard, deviations (each verified against its actual doc comment — the Mode aliasing row was initially inverted and corrected), and structural costs disclosed. `l`'s post-fix columns marked PENDING |

| 2026-12-29 | WP7 | **Load disclosure corrected.** Every `l` run was labelled "idle" in the results docs and this log, but each run's `environment.txt` recorded otherwise: phase 1 started at load 14.88, phases 2–3 at **35.90** (1.5× threads), phase 4 at 6.04. A background qemu VM (up since 12-28 11:28) was present for every run. Control experiment (the `root` arm is identical code in the loaded `2204-l` and the clean `1439-l`): 93/111 suite-3 cells tie, 16 move ≤ 5 %, and the two longest cells (`PercentileT2` at 131k/1M) were inflated 15 % with ±9–18 % intervals. Nine `2204-l` cells with intervals ≥ ±10 % are relabelled inconclusive on l (none flips a verdict; m5's clean run decides each). `docs/bench/load-audit.md` records the table, the control, and the rule adopted: quote `environment.txt` verbatim, flag ≥ ±5 % intervals as inconclusive, disclose any start above 0.5× threads |

| 2026-12-29 | WP7 | **Phase 4 closed on both machines.** l's post-fix Tier-3 column (`1523-l`): every family noise-tied vs root at n ≥ 1k except LinearRegression (+38…+71% on x86 vs +15…+46% on arm64 — the two struct copies cost more here). KendallTau x86 record: 690 s/op at n=1M (2× m5), gen within ~4%; the 1M cells carry ±12% intervals (11.5-min iterations) and are inconclusive on l by the audit rule — m5's +1.1% decides |
| 2026-12-29 | WP7 | Case study on l is *more* favourable to gen (−50/−58/−32% vs m5's −47/−24/−21%), and the root-arm control shows the reason is not gen: root's float64 `Median` is disproportionately slow on this x86 core at small n (37.6 vs 10.7 µs at n=1k, identical code, 3.5×) while gen's uint32 sort is 1.8×. Reported as found on both machines; no cherry-picking. The case-study code comment ("3 kernel round trips") was stale — both arms make two conversion passes, gen's are separate with their own allocation; corrected |
| 2026-12-29 | WP7 | Matrix on l: all twelve types hold (`1609-l`); the float64 fast path shows there too (Mean 747 ns vs 2000–3900). Float sorts cost 2.5–3× integer sorts on this core (m5 ~1.2×) — the same x86 effect as the case-study control. The Tier-3 run's own matrix phase was hit by an interference burst — three *consecutive* cells (int32/int64/uint Median) at ~66 µs with 45–106 µs ranges, while `int` (int64 on amd64) read 26 µs in the same run — so the type could not be the cause. Disclosed, discarded, superseded by the standalone run rather than averaged |
| 2026-12-29 | WP7 | PR description completed with both machines' final columns (`ed2730f`) |

| 2026-12-29 | WP7 | **Dev benchmark tier added** (`677e4e4`). Measured shape: wall time is per cell (~0.56 s per cell per count on l), so the n=1M cells are a quarter of every suite's cells and 92% of suite 4's time; KendallTau/1M alone is over an hour per arm with a ±12% interval. `bench-gen-dev`: count=3, sizes ≤ 131072, suites 1–4 + case study, ~15–20 min — resolves ≥ ~10% changes, cannot establish a noise-tie. KendallTau/1M is opt-in (`BENCH_KENDALL_FULL=1`). `benchRun` takes `BENCH_COUNT`/`BENCH_BENCHTIME` and stamps the tier into `environment.txt` so a dev run can never be read as acceptance data. Methodology amendment in design-benchmarks §6 |
| 2026-12-29 | WP7 | `l` is a shared machine and could not be kept clean: its suite-1/2 re-run (`1626-l`) was hit by other sessions' builds (load 20–35) and half its cells carry the burst signature — disclosed in `load-audit.md`, kept as a rough cross-check only. The queued x86_64 flake check was detached from it before it could run on the busy machine. **hp5 added as a fourth environment** (Ryzen 5 PRO 2400G, Zen 1, idle x86_64-linux; `44a2efa`): `sync-hp5`, `bench-hp5` (dev tier by default, tier knobs via env). hp5 chain running: dev tier → acceptance suites 1–3 + micro → flake check; m5 dev tier in parallel |

| 2026-12-29 | WP7 | **Dev tier tuned on measurement, not guesswork.** (1) My "15–20 min" estimate was wrong: the count=3, 1 s sweep took 48 min on both machines, of which only 9 min were timed loops — the rest is Go's per-cell `b.N` ramp-up, paid per cell per count, so cell count and benchtime matter more than count. (2) count=3 was statistically void: benchstat's Mann–Whitney test reaches p=0.10 at best with three samples a side, so every dev cell read "~". Final dev tier: **count=5, 300 ms, ≤131k — 23 min**; validated on m5 against acceptance data: flags the structural effects (LinearRegression +47/+15%, Covariance +13/+15%, WeightedMean +45/+57%), reads true ties as ties (Chebyshev, KendallTau), and its sub-1% "significant" deltas are handled by the pre-registered ±5% noise band. For one family, `BENCH_PAT` + `BENCH_COUNT=5 BENCH_MAX_N=131072` on `bench-gen-pat` takes minutes (`1efca0b`) |

| 2026-12-29 | WP7 | **Clean x86 column landed (hp5) — phases 1 and 2 re-read from it** (`78fac30`). The nine cells the load audit left inconclusive are settled (seven ties/within band; `Median/8/sorted` −10%, `Mean/8` +65% — dispatch, ~6 ns on Zen 1). H6 upgraded to PASS on x86 (+0.05%/−1.35%); H7 confirmed on x86 (−19%/−59%). Two suite-2 deviations attributed with compiler evidence: root's `Min` calls `input.Get(i)` 2–3× per element through `Float64Data` (gen's `MovingMin` −20%); root's `Sum` inlines into its window loop while `Sum[T]` cannot be inlined (gen's `MovingSum` +18%). One hypothesis tested and **rejected**: that root's `sort.Float64sAreSorted` was the interface-dispatched `sort.IsSorted` — in Go 1.27 it is `slices.IsSorted`; not recorded anywhere as a finding. `Mode/all-equal` (gen −16…−20%, same sign on m5) stays unattributed: line-for-line the same algorithm. x86_64 flake check green on hp5 |

| 2026-12-30 | WP7 | **The x86 column is complete from the one idle machine** (`ae33c79`, `bc0ada6`): phases 3, 4 and the matrix on hp5 agree with the clean `l` runs on every verdict. H4: every n ≥ 1k suite-3 cell within ±0.9%. One new x86-only deviation, disclosed, not a regression: `Correlation` in float32 +8…+11% on hp5 (m5 had it tied) — a two-argument family, the same structural aliasing gap as Covariance/WeightedMean. LinearRegression's struct-copy cost grows with the core's memory cost (+15…+46% m5, +38…+71% l, +48…+96% hp5). Matrix on hp5: all twelve types hold, fast path visible (871 ns vs 3.2–4.6 µs). Scoreboard: nothing pending |

| 2026-12-30 | PR | **Fork-internal PR opened: `randomizedcoder/stats#1`** (`generics-design` → `master`, 106 files). Upstream's CI ran against the branch on GitHub's runners and is green on every check: PR title, golangci-lint, the four-job test matrix on amd64 and arm64 (Go 1.27.4 and stable; the 100% coverage gate passes there), and the benchmark `compare` jobs, each reporting "0 benchmarks more than 35% slower with p < 0.05" for the root package base vs head. One thing learned for the upstream submission: the PR title must be a conventional commit (`pr-title.yml`), so it is `feat(gen): add a generic statistics package stats/gen` — recorded in `docs/upstream-pr.md` §6. Pushing and opening the PR were done with the `randomizedcoder` identity; nothing was sent upstream |

| 2026-12-30 | Review | **Reviewed `1fb911c` (monotonic-deque moving extrema)** — record in `docs/bench/review-moving-extrema.md`; the follow-on work is designed and planned in `docs/design-perf.md`, `docs/perf-implementation-plan.md`, and tracked in `docs/perf-progress.md` (these supersede an interim `perf-review-plan.md`). Summary of the review: The commit is correct and well disclosed; verified on idle hp5 (base vs head): 58×/56× at window 1000 for float64/uint32, 3.1× at window 32, tied at 16; costs reproduce (+1 alloc above window 64; all-NaN 3×). An oracle of 1,800 seeded random cases over seven patterns is bitwise equal to the scalar reference and to root. Two findings for follow-up (plan item A6): the permanent suites only exercise window 4, so nothing guards the new path; and the crossover is conservative — the deque's time is flat in the window, so float64 already wins at window 12–16. The plan inventories every function by complexity class, fixes a six-step loop per item (hypothesis → oracle → prototype → idle-machine measure → keep-or-drop → land), and orders the work: `Describe` (nine sorts → one), `KendallTau` (O(n²) → O(n log n)), selection for single order statistics, `MovingMedian`, `Range`, then the root-side proposals. Three candidates are rejected at triage for breaking exactness (map-based `Mode`, one-pass variance, float sliding windows) |

## Post-run log 2026-12-29

| Date | What ran | Load (uptime) | Result artifact |
| --- | --- | --- | --- |
| 2026-12-28 22:04–00:29 | Suites 1+2+3 acceptance, count=10, `l` — PASS, 6910 rows | **load 35.90 at start** — heavily loaded; ≥±10 %-CI cells inconclusive (`load-audit.md`) | `docs/bench/runs/20261228-2204-l` |
| 2026-12-28 22:46–07:33 | Suites 1+2+3+4, case study, matrix (pre-fix converters, pre-`ed38e95` randValue), count=10, dave-m5 — PASS, 8660 rows | load 2.62 falling | `docs/bench/runs/20261228-2246-dave-m5` |
| 2026-12-29 07:59– | Suite-3 post-fix re-run, count=10, dave-m5 — PASS, 1860 rows | load 1.84 | `docs/bench/runs/20261229-0759-dave-m5` |
| 2026-12-29 01:13–15:2x | Suite 4 + case study + matrix, count=10, `l` — PASS (KendallTau n=1M ≈ 13 min/iteration on the pinned core) | load 6.04 (background VM) |
| 2026-12-29 14:39–15:1x | Suite-3 post-fix re-run, count=10, `l` — PASS, 1860 rows | load 4.31 (background VM) | `docs/bench/runs/20261229-1439-l` |
| 2026-12-29 15:23–16:0x | Tier-3 post-fix re-run (Chebyshev, regressions, case study, matrix), count=10, `l` — PASS, 1630 rows; its matrix phase caught an interference burst (disclosed, superseded by the run below) | load 6.46 (background VM) | `docs/bench/runs/20261229-1523-l` |
| 2026-12-29 16:09–16:2x | 12-type matrix, count=10, `l` — PASS, 480 rows (the clean l matrix column) | load 10.8 (own build spike) | `docs/bench/runs/20261229-1609-l` |
| 2026-12-29 16:26–18:2x | Suites 1+2 + micro, count=10, `l` (intended as the clean x86 column) — PASS, 5050 rows, but **contaminated**: other sessions' builds from ~17:05 (load 20–35); 253/505 cells carry the burst signature | load 9.8, then 20–35 | `docs/bench/runs/20261229-1626-l` |
| 2026-12-29 18:55–19:43 | Dev tier, first cut (count=3, 1 s, ≤131k), dave-m5 and hp5 — PASS, 1764 rows each, **48 min** (only 9 min of it timed loops) | load 1.9 / 0.08 | `20261229-1855-dave-m5`, `20261229-1855-hp5` |
| 2026-12-29 19:52–20:06 | Dev tier, 300 ms benchtime (count=3), dave-m5 — PASS, 14 min | load 1.9 | `20261229-1952-dave-m5` |
| 2026-12-29 20:06–20:29 | **Dev tier final (count=5, 300 ms, ≤131k)**, dave-m5 — PASS, 2940 rows, 23 min | load 1.9 | `20261229-2006-dave-m5` |
| 2026-12-29 19:40–22:24 | **Acceptance: suites 1–3 + micro, count=10, all sizes, hp5 — PASS, 6910 rows, 0 of 691 cells ranged > 1.10×** — the clean x86 column; then the x86_64 `nix flake check`: all checks passed | load 0.08 | `20261229-1940-hp5` |
| 2026-12-29 22:59–00:24 | hp5: suite 3, count=10, all sizes — PASS, 1860 rows, 0 of 186 cells ranged > 1.10× | load 0.00 | `20261229-2259-hp5` |
| 2026-12-29 00:24–01:07 | hp5: suites 4+6+matrix, count=10 — PASS, 1630 rows, 2 of 163 cells ranged > 1.10× (disclosed, neither a close call) | load 0.00 | `20261229-2344-hp5` |
| 2026-12-29 08:50– | Tier-3 + matrix + case study post-fix, count=10, dave-m5 — PASS | load 1.83 | `docs/bench/runs/20261229-0850-dave-m5` |
| 2026-12-29 09:40– | Chebyshev + regressions + case study post-fix, count=10, dave-m5 — PASS | load 1.67 | `docs/bench/runs/20261229-0940-dave-m5` |
| 2026-12-29 10:14– | LinearRegression re-measure (working dispatch), count=10, dave-m5 — PASS | load 2.64 | `docs/bench/runs/20261229-1014-dave-m5` | `docs/bench/runs/20261229-0113-l` |

Verdicts recorded: phase 2 (H1 extension PASS; ChebyshevDistance
breach → **fixed, post-fix noise-tied**), phase 3 (H4 breach →
lever pulled → **passes post-fix on m5**; H3 single-input tied
post-fix), phase 4 (Tier 3 float32 vs manual PASS except
LinearRegression — **struct-copy-bound by construction, disclosed**;
case study tables in, post-fix stable), matrix (12-type record; uint
rows invalid → `randValue` fixed `ed38e95`, valid re-run recorded in
results-matrix.md). Scoreboard updated through H3′/H4′.
