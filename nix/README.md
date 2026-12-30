# nix/README.md

Nix support for the stats fork, modeled on the xtcp2 layout: a thin
`flake.nix` orchestrator, with every concern in a module under `nix/`.

## Layout

| Path | Concern |
| --- | --- |
| `flake.nix` | Thin orchestrator; wires `nix/` into flake outputs |
| `nix/default.nix` | Per-system aggregator |
| `nix/versions.nix` | Pinned tool versions (go, golangci-lint, nixfmt) |
| `nix/lib/go-derivation.nix` | Shared hermetic Go sandbox (one derivation pattern) |
| `nix/packages.nix` | `packages.stats` — the compiled library archive |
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
nix build .#checks.x86_64-linux.go-test -L        # go test ./...
nix build .#checks.x86_64-linux.go-race -L        # go test -race ./...
nix build .#checks.x86_64-linux.go-vet -L         # go vet ./...
nix build .#checks.x86_64-linux.gofmt -L          # gofmt -l .
nix build .#checks.x86_64-linux.golangci-lint -L  # golangci-lint run ./...
nix build .#checks.x86_64-linux.nix-fmt -L        # nixfmt --check *.nix
```

## Hermeticity

The library has no module dependencies (`go.mod` requires nothing), so no
vendoring exists. Every Go derivation runs against a writable copy of the
source with `GOPROXY=off`, `GOTOOLCHAIN=local`, `GOFLAGS=-mod=mod` and
`CGO_ENABLED=0` (`go-race` overrides the last one: the race detector
needs cgo). Anything that tries to reach the network fails loudly.

- `nix run .#bench-gen-dev` — dev tier: count=5, 300 ms benchtime, sizes up to 131072, suites 1–4 + case study (~20 min). For iteration only; it cannot establish a noise-tie, and `environment.txt` labels it `tier: dev`. Count is 5 because benchstat cannot reach p < 0.05 with fewer than four samples per side.
