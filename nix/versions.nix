# nix/versions.nix
#
# Pinned tool versions for the stats flake.
#
# Single source of truth — every other module reads from here.
# Changing a version here propagates to dev shell, package and checks.
#
{ pkgs }:

{
  # Go toolchain — the latest Go release, as nixpkgs packages it. Keep
  # go.mod's `go` line at or below this (the module declares go 1.27.4;
  # the dev shell's toolchain is a later patch of the same minor).
  go = pkgs.go_1_27;

  # Static analysis. The repo's .golangci.yml is a version: "2" config, so
  # this must stay a golangci-lint >= 2.0.
  inherit (pkgs) golangci-lint;

  # Nix formatting (nix/checks/nix-fmt.nix)
  inherit (pkgs) nixfmt;

  # benchstat, built from golang.org/x/perf (nix/benchstat.nix): the
  # module has no tagged releases and the pinned nixpkgs does not
  # package it. To bump, change rev, set both hashes to obviously
  # wrong values and read the right ones off `nix build .#benchstat`.
  benchstat = {
    rev = "331cfee220ce54d788076ce2dacde2fcfb53519a";
    version = "unstable-2026-12-09";
    srcHash = "sha256-J3q3c7/4euHzsuOUcVCDtRl7HaE8CkRxLyx5APCCFZ4=";
    vendorHash = "sha256-3sBprIwhIq9hnEWfqcSgPeOAhvH3yV5NG3pE83LW2c8=";
  };
}
