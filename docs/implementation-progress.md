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
| WP2 | Infra + nix apps + aarch64-darwin + m5 track | Not started | — |
| WP3 | Tier 1 core + tables + oracle + suite 1 | Not started | — |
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

### WP2 — infrastructure (not started)

- [ ] `gen/benchdata_test.go` datasets
- [ ] `gen/benchmark_sink_test.go` sink + AST checker
- [ ] Arm runner helpers
- [ ] Micro suite (H6 guard): Convert / Sort / Diff / IsNaN / Loop
- [ ] `TestGenTier1AllocFree` harness
- [ ] Nix apps `bench-gen-smoke`, `bench-gen`
- [ ] Flake `aarch64-darwin`; `go-race` Linux-only
- [ ] `nix run .#sync-m5` + runbook section below filled in
- [ ] `nix flake check` green on `l` and on dave-m5

### WP3 — Tier 1 core (not started)

- [ ] `Min`, `Max`, `ArgMin`, `ArgMax`, `Sum`, `Mode`, `Median`
- [ ] Table-driven tests, 12-type matrix, all four case classes
- [ ] Parity oracle + `TestInputsNotMutated` + `TestNoSharedBacking`
- [ ] Suite-1 benchmarks (arms N/G/M, P for Median)
- [ ] `docs/bench/results-phase1.md`, both environments
- [ ] H1, H2, H5 verdicts recorded above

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
