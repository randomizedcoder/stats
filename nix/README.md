# nix/README.md

Nix support for the stats fork, modeled on the xtcp2 layout: a thin
`flake.nix` orchestrator, with every concern in a module under `nix/`.

## Layout

| Path | Concern |
| --- | --- |
| `flake.nix` | Thin orchestrator; wires `nix/` into flake outputs |
| `nix/default.nix` | Per-system aggregator |
| `nix/versions.nix` | Pinned tool versions (go, golangci-lint, nixfmt, benchstat) |
| `nix/lib/go-derivation.nix` | Shared hermetic Go sandbox (one derivation pattern) |
| `nix/packages.nix` | `packages.stats` — the compiled library archive |
| `nix/benchstat.nix` | `packages.benchstat` — built from golang.org/x/perf at a pinned commit |
| `nix/apps.nix` | `apps.*` — the benchmark tiers, machine syncs and `perf-ab` |
| `nix/devshell.nix` | `nix develop` environment |
| `nix/checks/` | One file per `nix flake check` target |

## Commands

```
nix develop                     # dev shell (go, golangci-lint, gofmt, nixfmt, gopls)
nix build .#stats               # compile the library (result/stats.a)
nix flake check                 # everything below
```

Individual checks (add `-L` to stream logs):

```
nix build .#checks.x86_64-linux.go-test -L         # go test ./...
nix build .#checks.x86_64-linux.go-coverage -L     # every statement of . and ./gen covered (scripts/check-coverage.sh)
nix build .#checks.x86_64-linux.go-bench-smoke -L  # every benchmark of both packages runs once (dev tier's sizes)
nix build .#checks.x86_64-linux.go-race -L         # go test -race ./...
nix build .#checks.x86_64-linux.go-vet -L          # go vet ./...
nix build .#checks.x86_64-linux.gofmt -L           # gofmt -l .
nix build .#checks.x86_64-linux.golangci-lint -L   # golangci-lint run ./...
nix build .#checks.x86_64-linux.nix-fmt -L         # nixfmt --check *.nix
nix build .#checks.x86_64-linux.benchstat -L       # benchstat runs and prints its verdict format
```

Base against head, for one optimisation (`docs/design-perf.md` §7.1):

```
nix run .#perf-ab -- 8915ba4                      # default pattern: ^BenchmarkMovingExtrema$
nix run .#perf-ab -- <base-rev> '^BenchmarkGenMovingMin/'
```

Both sides run from temporary trees: the base revision from
`git archive` plus the head's `gen/*_test.go` files, so both compile
the same benchmark (a test file that names things only the head has
carries a line `// perf-ab: head-only` and stays off the base side); the head is HEAD plus the working tree's `gen/`
and module files, uncommitted changes included, and
`environment.txt` says which it was. Each side runs with
`BENCH_COUNT` (10) samples at `BENCH_BENCHTIME` (80ms) on one CPU.

A tight kernel's speed depends on where the linker places it (the
moving-extrema deque runs 1.7 or 2.7 ms on hp5 depending only on
which test files are linked), so the pair is measured in
`BENCH_LAYOUTS` (2) code layouts — the second adds a small padding
function to both trees — and the `layout-spread.txt` table gives
every cell's head/base ratio in each, flagging the cells that move
by more than ten points as LAYOUT-SENSITIVE.

Results land in `docs/bench/runs/<date>-perf-<pattern>-<host>/`
(`layoutN-base-*.txt`, `layoutN-head-*.txt`,
`layoutN-comparison.txt`, `layout-spread.txt`, `environment.txt`).
On a machine whose load exceeds 0.5 x its thread count the run
completes, is recorded as not clean, and exits 3.

## Hermeticity

The library has no module dependencies (`go.mod` requires nothing), so no
vendoring exists. Every Go derivation runs against a writable copy of the
source with `GOPROXY=off`, `GOTOOLCHAIN=local`, `GOFLAGS=-mod=mod` and
`CGO_ENABLED=0` (`go-race` overrides the last one: the race detector
needs cgo). Anything that tries to reach the network fails loudly.

One build-time exception: `packages.benchstat` is built from
`golang.org/x/perf`, whose module dependencies `buildGoModule` fetches
through the Go module proxy in a fixed-output derivation, pinned by
`vendorHash` in `nix/versions.nix`. It is a build input of `perf-ab`
and of the `benchstat` check only; the library, its checks and the
benchmark tiers never touch it.

- `nix run .#bench-gen-dev` — dev tier: count=5, 300 ms benchtime, sizes up to 131072, suites 1–4 + case study (~20 min). For iteration only; it cannot establish a noise-tie, and `environment.txt` labels it `tier: dev`. Count is 5 because benchstat cannot reach p < 0.05 with fewer than four samples per side.
