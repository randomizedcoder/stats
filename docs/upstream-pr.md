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
   - `Mode`'s `make([]float64, 5)`: five zero slots never returned;
     the all-distinct path grows past cap 5 and reallocs anyway —
     `make(0, 5)` removes one wasted alloc per call. gen mirrors the
     current behavior, so flip them together.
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

## 5. Submission mechanics

- Fork: this repo's `main` is the fork branch; upstream remote is
  `github.com/montanaflynn/stats`. Squash/rebase the WP commits
  into reviewable units (gen package, tests, benchmarks, docs).
- Target branch: upstream `master`. CI runs `go vet`, `gofmt`,
  golangci-lint, and the test matrix.
- Title candidates: "Add generic statistics package `stats/gen`" —
  the upstream README already advertises `Float64Data`, so position
  gen as its sibling, not its replacement.
