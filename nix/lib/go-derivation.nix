# nix/lib/go-derivation.nix
#
# mkGoDerivation: the shared sandbox for every Go check and the library
# package.
#
# Goals:
#   - One place for the hermetic Go environment: CGO off, GOPROXY=off
#     (nothing to fetch — go.mod requires no modules), GOTOOLCHAIN=local
#     (never download a toolchain), GOFLAGS=-mod=mod.
#   - The command's stdout/stderr goes to a log file; on failure the log
#     is printed and the derivation fails, on success it lands in $out.
#   - A writable copy of the source: Go refuses to write caches or
#     coverage into the read-only store path.
#
# Usage:
#   mkGoDerivation "stats-go-test" {
#     command = "go test ./...";
#   }
#   mkGoDerivation "stats-go-race" {
#     env = { CGO_ENABLED = "1"; };   # the race detector needs cgo
#     command = "go test -race ./...";
#   }
#
# The command runs from the repo root and its nonzero exit fails the
# derivation. A multi-line command is one unit under errexit: its first
# failing line ends it with that line's status. It may write files into
# $out (see nix/packages.nix), in which case the log is copied to
# $out/build.log instead.
#
{
  pkgs,
  lib,
  go,
  src,
}:

name:
{
  extraInputs ? [ ],
  env ? { },
  command,
}:
let
  envDefaults = {
    HOME = "$(mktemp -d)";
    GOCACHE = "$(mktemp -d)";
    CGO_ENABLED = "0";
    GOTOOLCHAIN = "local";
    GOPROXY = "off";
    GOFLAGS = "-mod=mod";
  };
  envAll = envDefaults // env;
  exports = lib.concatMapStringsSep "\n" (k: "export ${k}=${envAll.${k}}") (lib.attrNames envAll);
in
pkgs.runCommand name
  {
    nativeBuildInputs = [ go ] ++ extraInputs;
    inherit src;
  }
  ''
    set -euo pipefail
    cp -r $src/. ./stats && chmod -R +w ./stats
    cd ./stats
    ${exports}
    log=$(mktemp)
    # The command runs as one unit in a subshell that redirects as a
    # whole — appending the redirection to the command text itself would
    # bind it to the last line only, leaving the other lines unlogged and
    # unchecked. Errexit is active inside the subshell and suspended
    # around it, so the status is captured here and reported through the
    # log.
    set +e
    (
      set -e
      ${command}
    ) >"$log" 2>&1
    status=$?
    set -e
    if [ "$status" -ne 0 ]; then
      cat "$log"
      exit 1
    fi
    if [ -d "$out" ]; then
      cp "$log" "$out/build.log"
    else
      cat "$log" > "$out"
    fi
  ''
