# nix/checks/go-race.nix
#
# `go test -race ./...` — the same suite under the race detector.
#
# `-race` requires cgo, so this check runs with CGO_ENABLED=1 (the
# go-derivation default is 0) and a C compiler on PATH for cgo — the
# sandbox stdenv ships without one, hence the explicit gcc.
#
{
  pkgs,
  mkGoDerivation,
}:

mkGoDerivation "stats-go-race" {
  extraInputs = [ pkgs.gcc ];
  env = {
    CGO_ENABLED = "1";
  };
  command = "go test -race ./...";
}
