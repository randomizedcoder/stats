# nix/devshell.nix
#
# Developer environment. `nix develop` lands here.
#
# Goals:
#   - Every contributor tool already on PATH (go, gofmt via go,
#     golangci-lint, nixfmt, gopls)
#   - One discoverable helper: `stats-help` prints the common commands.
#   - No magic env vars — keep the shell predictable.
#
{
  pkgs,
  versions,
}:

let
  # Shell-entry banner. A writeShellApplication rather than a shellHook
  # function so its bash is shellcheck'd, and so `stats-help` still
  # resolves after the user runs `exec bash`.
  statsHelp = pkgs.writeShellApplication {
    name = "stats-help";
    runtimeInputs = [ pkgs.coreutils ]; # cat
    text = ''
      cat <<'EOF'

      stats dev shell
      ===============
      Build & test:
        nix build .#stats                     Compile the library (result/stats.a)
        go test ./...                         Unit tests
        go test -race ./...                   Race tests (cgo is on in the shell)
        go test -bench=. -benchmem            Benchmarks
        go test -coverprofile=coverage.out    Coverage (+ `go tool cover -html`)

      Static analysis (fix issues, do not ignore):
        golangci-lint run ./...               Lint (per .golangci.yml)
        gofmt -l .                            Formatting (prints offenders)
        nixfmt **/*.nix                        Format Nix files

      Everything `nix flake check` runs is also buildable directly:
        nix flake check                       The whole suite
        nix build .#checks.x86_64-linux.go-test -L    One check, streamed logs

      Design doc for the planned generics work:
        docs/design-generics.md

      EOF
    '';
  };
in
pkgs.mkShell {
  name = "stats-dev";

  packages = [
    versions.go
    versions.golangci-lint
    versions.nixfmt
    pkgs.gopls
    statsHelp
  ];

  shellHook = ''
    # CGO on so `go test -race` works out of the box (the checks that
    # need cgo set it per-derivation in nix/lib/go-derivation.nix).
    export CGO_ENABLED=1
    # Resolves from PATH (the statsHelp package), not as a shell function.
    stats-help
  '';
}
