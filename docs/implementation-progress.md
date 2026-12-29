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
| WP2 | Infra + nix apps + aarch64-darwin + m5 track | **Done** | `<WP23>` (shared commit with WP3: harness only fully exercised once real functions exist) |
| WP3 | Tier 1 core + tables + oracle + suite 1 | **In progress** | functions + tests + benchmarks landed; acceptance runs + `results-phase1.md` pending |
| WP4 | Tier 1 remainder + suite 2 | Not started | — |
| WP5 | Tier 2 + suite 3 | Not started | — |
| WP6 | Tier 3 + suite 4 | Not started | — |
| WP7 | Case study + polish | Not started | — |

## Hypothesis scoreboard

Verdicts per `docs/design-benchmarks.md` §3. Empty until WP3 lands.

| # | Hypothesis | Verdict | Evidence |
| --- | --- | --- | --- |
| H1 | Tier 1 `[T]` beats manual pipeline | — | — |
| H2 | Tier 1 `[float64]` matches root | — | — |
| H3 | Tier 2 `[T]` matches manual | — | — |
| H4 | Tier 2 `[float64]` ≤ root + 15% | — | — |
| H5 | Tier 1 zero allocations | — | — |
| H6 | Stencil/dictionary overhead invisible | — | — |
| H7 | Cache effect at n=1M (exploratory) | — | — |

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
- [ ] First `nix flake check` on dave-m5 (with the acceptance run below)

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
- [ ] Acceptance run on `l` + dave-m5; `docs/bench/results-phase1.md`
- [ ] H1, H2, H5 verdicts recorded in the scoreboard

### WP4 — Tier 1 remainder (not started)

- [ ] 17 functions per plan WP4
- [ ] Suite-2 benchmarks; `results-phase2.md`
- [ ] H1/H5 hold for new families

### WP5 — Tier 2 (not started)

- [ ] Delegation wrappers + `Quartiles[T]`/`Outliers[T]`/`Description[T]`
- [ ] Truncation + 2^53 rows; parity oracle
- [ ] Suite-3 benchmarks; `results-phase3.md`
- [ ] H3 verdict; H4 quantified (lever decision if > +15%)

### WP6 — Tier 3 (not started)

- [ ] Float-only set + `Coordinate[T]`/`Series[T]`
- [ ] Integer-instantiation compile-rejection test
- [ ] Suite-4 benchmarks; `results-phase4.md`; H3 holds

### WP7 — case study and polish (not started)

- [ ] Suite-6 case study; full matrix report; compile-time note
- [ ] README/DOCUMENTATION + `gen` examples
- [ ] Upstream-PR checklist started

## dave-m5 runbook

Sync and run procedure per implementation-plan §2. Record every
benchmark session here — machine, date, load, what ran — so results
files can be traced to conditions.

| Date | What ran | Load (uptime) | Result artifact |
| --- | --- | --- | --- |
| 2026-12-28 | Repo synced by hand (rsync, pre-WP2) — not a benchmark run | — | — |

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
