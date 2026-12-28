# nix/checks/default.nix
#
# Aggregates every `nix flake check` target.
#
# Each is also buildable directly, with streamed logs:
#   nix build .#checks.x86_64-linux.<name> -L
#
{
  pkgs,
  lib,
  mkGoDerivation,
  src,
  versions,
}:

{
  # `go test ./...` — the full unit suite, matching `make test` minus race.
  go-test = import ./go-test.nix { inherit mkGoDerivation; };

  # `go test -race ./...` — the race detector needs cgo, hence a C
  # compiler (pkgs.gcc) and CGO_ENABLED=1.
  go-race = import ./go-race.nix {
    inherit
      pkgs
      mkGoDerivation
      ;
  };

  # `go vet ./...`
  go-vet = import ./go-vet.nix { inherit mkGoDerivation; };

  # `gofmt -l .` — fails on any unformatted file.
  gofmt = import ./gofmt.nix { inherit mkGoDerivation; };

  # `golangci-lint run ./...` per .golangci.yml (a version: "2" config).
  golangci-lint = import ./golangci-lint.nix {
    inherit mkGoDerivation;
    golangci-lint = versions.golangci-lint;
  };

  # `nixfmt --check` over every *.nix in the repo.
  nix-fmt = import ./nix-fmt.nix {
    inherit
      pkgs
      lib
      src
      versions
      ;
  };
}
