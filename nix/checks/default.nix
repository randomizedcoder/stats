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
  benchstat,
}:

let
  goChecks = {
    # `go test ./...` — the full unit suite, matching `make test` minus race.
    go-test = import ./go-test.nix { inherit mkGoDerivation; };

    # `go vet ./...`
    go-vet = import ./go-vet.nix { inherit mkGoDerivation; };

    # `gofmt -l .` — fails on any unformatted file.
    gofmt = import ./gofmt.nix { inherit mkGoDerivation; };

    # Every statement of the library and of gen is covered by a test,
    # through scripts/check-coverage.sh as in CI.
    go-coverage = import ./go-coverage.nix { inherit mkGoDerivation; };

    # Every benchmark of both packages runs once at the dev tier's sizes.
    go-bench-smoke = import ./go-bench-smoke.nix { inherit mkGoDerivation; };

    # `golangci-lint run ./...` per .golangci.yml (a version: "2" config).
    golangci-lint = import ./golangci-lint.nix {
      inherit mkGoDerivation;
      golangci-lint = versions.golangci-lint;
    };
  };
in
goChecks
# `go test -race ./...` — the race detector needs cgo, hence a C
# compiler (pkgs.gcc) and CGO_ENABLED=1. pkgs.gcc is not part of the
# darwin stdenv, so this check is Linux-only; on aarch64-darwin the
# flake skips it rather than inventing a clang detour.
// lib.optionalAttrs pkgs.stdenv.hostPlatform.isLinux {
  go-race = import ./go-race.nix {
    inherit
      pkgs
      mkGoDerivation
      ;
  };
}
// {
  # `nixfmt --check` over every *.nix in the repo.
  nix-fmt = import ./nix-fmt.nix {
    inherit
      pkgs
      lib
      src
      versions
      ;
  };

  # benchstat runs and prints the verdict format the A/B tooling
  # and the results write-ups quote.
  benchstat = import ./benchstat.nix {
    inherit
      lib
      pkgs
      benchstat
      ;
  };
}
