# Upstream PR checklist

The endgame doc: everything the PR (or PRs) to
`github.com/montanaflynn/stats` needs, assembled from the work here.
Nothing in this file is new engineering — it is the extraction plan
for what already exists.

## 1. Shape of the contribution

One PR or a stack, decided by reviewer appetite:

1. **`stats/gen` package** (the main event): `gen/` sources +
   `gen/*_test.go` (tables, parity oracle, purity, examples,
   benchmarks). Self-contained; no root-package changes.
2. **Root fixes found along the way** (each optional, each a
   separate small PR first, so the main PR has no root diff):
   - ~~`Mode`'s `make([]float64, 5)`~~ — **investigated and closed
     as a no-op**: `make([]float64, 0, 5)` produces identical
     values on 9 probe inputs (including 6- and 7-mode cases that
     grow past cap 5) and identical allocations (3.0 allocs/op
     both, `testing.AllocsPerRun`). The five zero slots never leak
     (the first mode write is always the `append(mode[:0], …)`
     reset), and the `>5` growth path reallocs identically from
     either form. No upstream PR.
   - Anything else the parity oracle surfaced is listed in
     `docs/bench/results-phase*.md` deviations sections; each is
     either pinned-and-documented (no root change) or a root PR.

## 2. PR description skeleton

- **Why**: float32 pipelines, uint32/uint64 telemetry, int64 counters
  — data that is not float64 and today pays a manual conversion
  round trip (or silently rounds above 2^24/2^53). The case-study
  table from `docs/bench/results-phase4.md` (or `-case-study`
  section) goes here verbatim.
- **What**: the three-tier design (native kernels / delegation with
  one conversion each way / Float-only types where integers would
  truncate to 0 — a compile error, not a silent 0). Local
  constraints, zero new dependencies. Point at
  `docs/design-generics.md` for the full review.
- **Safety**: the parity oracle — for `float64` inputs every gen
  function must reproduce root's values, sentinel errors, and
  allocation profiles call for call. The suite-2 float64 limit row
  (2^53) shows the delegation boundary is understood and pinned.
- **Evidence**: the scoreboard table + per-phase verdicts
  (`docs/bench/*`), both machines, load disclosed.
- **Not in scope**: root API changes, `x/exp/constraints` (kept
  local deliberately), generics for `Float64Data` itself.

## 3. Evidence to extract

| Item | Source |
| --- | --- |
| Scoreboard (hypotheses × verdicts) | `docs/bench/scoreboard.md` |
| Phase 1 (Tier 1 core: H1, H2, H5–H7) | `docs/bench/results-phase1.md` |
| Phase 2 (Tier 1 remainder, suite 2) | `docs/bench/results-phase2.md` |
| Phase 3 (Tier 2, H3/H4 + gate decision) | `docs/bench/results-phase3.md` |
| Phase 4 (Tier 3, suite 4) | `docs/bench/results-phase4.md` |
| 12-type matrix (one-time record) | `docs/bench/results-matrix.md` |
| Case study table (the PR hook) | case-study section of results-phase4 |
| Environment + load disclosure | each results file's environment section |

Trim to the PR's audience: the case-study table, the scoreboard, and
links. Full data lives in the repo.

## 4. Reviewer-friendliness checklist

- [ ] Root package diff is zero (except the separate small PRs).
- [ ] `go test ./...` green on amd64 + arm64 (CI covers both).
- [ ] `golangci-lint` clean (same config as root CI).
- [ ] `gofmt` clean; no new dependencies in `go.mod`.
- [ ] Examples compile and their `// Output:` blocks are exact.
- [ ] `gen` doc.go opens with the one-paragraph pitch.
- [ ] Benchmark methodology (anti-DCE sink, count=10, both machines,
      load disclosed) summarized in the PR body, linked in full.
- [ ] The known deviations (zero-value-on-error vs root's NaN;
      `Mode` aliasing; unsigned `Diff` wrap) are called out in the
      PR body, each with its doc location — no surprises in review.

## 5. File classification for the PR

What the diff against upstream master contains, and where each piece
goes:

| Files | Destination |
| --- | --- |
| `gen/**` (sources, tables, parity, purity, examples, benchmarks) | the PR |
| `go.mod` (`go 1.27.4` + `godebug randautoseed=0`) | the PR — generics need ≥ 1.18; the floor is the toolchain the fork tested on; the godebug makes the global rand stream deterministic so the rewritten root test can predict it |
| `.github/workflows/go.yml` (CI matrix `1.17` → `1.27.4`, two lines) | the PR — mechanical consequence of the go.mod floor |
| `data_test.go` (drop deprecated `rand.Seed`; the seeded value was never read) | the PR — test-only, required for the module's own tests on Go 1.24+ |
| `random_test.go` (old test relied on mid-run `rand.Seed(42)`, a no-op since Go 1.24 — it cannot pass on modern Go as written) | the PR — test-only rewrite, same regression guarantee |
| ~~root `Mode` `make(0, 5)` alloc fix~~ | **closed as no-op** — measured identical values and allocations (see §1.2); no PR |
| `flake.nix`, `nix/`, `docs/`, `.gitignore` | fork-only; excluded (squash excludes these paths) |

Note: upstream's own CI already runs the arm64 matrix and enforces
100% statement coverage (`scripts/check-coverage.sh` is upstream's);
`gen` meeting that bar is part of the PR, not fork tooling.

## 6. Submission mechanics

- Fork: `randomizedcoder/stats`, default branch `master`; upstream
  is `github.com/montanaflynn/stats` (target branch `master`).
- **The PR title must be a conventional commit.** Upstream's
  `.github/workflows/pr-title.yml` enforces
  `^(feat|fix|perf|docs|test|refactor|chore|ci)(\(scope\))?!?: …`
  and fails the check otherwise. Use:
  **`feat(gen): add a generic statistics package stats/gen`** — the
  upstream README already advertises `Float64Data`, so gen is
  positioned as its sibling, not its replacement.
- **Staging PR in the fork: `randomizedcoder/stats#1`**
  (`generics-design` → `master`, opened 2026-12-30). It exists to
  review the whole change as one diff and to run upstream's CI
  against the branch on GitHub's own runners. All checks green:
  `pr-title`, `lint` (golangci-lint), `tests` (ubuntu-latest and
  ubuntu-24.04-arm × Go 1.27.4 and stable — this is where the 100%
  coverage gate runs), and the benchmark `compare` jobs on both
  architectures, each reporting *"0 benchmarks more than 35% slower
  with p < 0.05"* for the root package, base against head — CI's own
  confirmation that root is unaffected. Squash/rebase into
  reviewable units before submitting upstream (gen package, tests,
  benchmarks, docs).
