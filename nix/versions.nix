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
  # go.mod's `go` line compatible (the module currently declares go 1.17
  # and the generics subpackage planned in docs/design-generics.md will
  # bump it to 1.18).
  go = pkgs.go_1_27;

  # Static analysis. The repo's .golangci.yml is a version: "2" config, so
  # this must stay a golangci-lint >= 2.0.
  inherit (pkgs) golangci-lint;

  # Nix formatting (nix/checks/nix-fmt.nix)
  inherit (pkgs) nixfmt;
}
