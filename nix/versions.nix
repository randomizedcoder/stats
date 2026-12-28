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
}
