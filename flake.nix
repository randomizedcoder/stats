#
# flake.nix — stats
#
# Thin orchestrator. Every concern lives under ./nix/ and is wired up here.
# See ./nix/default.nix for the per-system aggregator.
#
# Quick references:
#   nix develop                     # dev shell (go, golangci-lint, gofmt, nixfmt)
#   nix build .#stats              # compile the library (result/stats.a)
#   nix flake check                # every check, one file each under ./nix/checks
#   nix build .#checks.x86_64-linux.go-test -L   # one check, streamed logs
#
# Also the second benchmark environment (docs/design-benchmarks §9):
#   nix run .#bench-gen-smoke     # fast benchmark validity pass
#   nix run .#bench-gen           # acceptance matrix -> docs/bench/runs/
#   nix run .#bench-m5            # sync + run on the Apple Silicon box + pull
#
# The library has no external dependencies (go.mod requires nothing), so
# every Go check runs against a plain writable copy of the source with
# GOPROXY=off and GOTOOLCHAIN=local: no network, no toolchain downloads,
# no vendoring. See nix/lib/go-derivation.nix.
#
{
  description = "stats — statistics package for Go, float64 today, generic numeric types planned (docs/design-generics.md)";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachSystem
      [
        "x86_64-linux"
        "aarch64-darwin"
      ]
      (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
          inherit (nixpkgs) lib;

          # The .git directory and nix-build's result symlinks never belong
          # in a check sandbox or a derivation input.
          src = lib.cleanSourceWith {
            src = ./.;
            filter = path: type: baseNameOf path != ".git" && baseNameOf path != "result";
          };

          aggregator = import ./nix {
            inherit
              pkgs
              lib
              src
              ;
          };
        in
        {
          inherit (aggregator)
            packages
            devShells
            checks
            apps
            ;
        }
      );
}
