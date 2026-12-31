# Compile-time cost

Pre-registered question (design-benchmarks §"questions this
design is trying to answer"): does the generic package cost
compile time, and what does a downstream build pay for it?

Environment: dave-m5 (M5 Pro, arm64, go 1.27.5), `CGO_ENABLED=0`,
cold build cache (`GOCACHE` pointed at a removed directory) for
every run, three runs each, 2026-12-29.

| build | cold wall time (3 runs) |
| --- | --- |
| root library only (`go build .`) | 1.28 / 1.31 / 1.32 s |
| whole fork, gen included (`go build ./...`) | 1.46 / 1.42 / 1.41 s |
| downstream app importing root, calling `stats.Mean` | 1.41 / 1.35 / 1.36 s |
| downstream app importing gen, calling `gen.Mean[float32]` | 1.39 / 1.32 / 1.35 s |

Readings:

- The gen package adds ~0.12 s (~9%) to a cold build of the whole
  fork — the cost of compiling one more package of ~40 files. It
  is not imported by the root package, so a build that does not
  reference `gen` never pays it.
- A downstream app pays the same cold-build time whether it
  imports root only or imports gen with one instantiation
  (deltas within run-to-run noise, ±0.05 s). Both configurations
  compile the same root dependency chain; gen's own package
  compile and the one instantiation of `Mean[float32]` are small
  next to it.
- Per-instantiation stenciling is therefore negligible at
  application scale: the delegation design (thin wrappers around
  root calls) keeps the generated code volume per instantiation to
  a conversion loop plus a call, not a copy of the kernel.

Methodological note: an earlier attempt at the downstream numbers
timed failing builds (a `go mod tidy` prerequisite was masked by
output redirection) and produced implausibly fast times; the table
above is from verified-successful builds only.

## DOCUMENTATION regeneration decision

Upstream regenerates `DOCUMENTATION.md` via `make docs`
(`godoc2md`). The tool no longer ships in `golang.org/x/pkgsite`
(the module's current release does not contain
`cmd/godoc2md`), and the fork changes no root doc comments, so
the committed `DOCUMENTATION.md` is already exactly what upstream's
process would produce for the root package. Regenerating with a
different tool would inject tool-drift churn into the upstream PR
with no content change. Decision: leave `DOCUMENTATION.md`
untouched; the PR does not modify it.
