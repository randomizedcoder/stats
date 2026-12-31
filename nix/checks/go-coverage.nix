# nix/checks/go-coverage.nix
#
# Every statement of the library and of gen is covered by a test.
#
# The gate CI's "Check coverage" step applies (scripts/check-coverage.sh,
# which fails on any uncovered statement), as a flake check so that it
# runs on each system the flake builds for. That matters: some statements
# execute on one architecture only, so each must pass the gate by itself.
#
# The profile comes from `go test` on the two packages that carry the
# contract. The example programs under examples/ have no tests and are
# not in it. CI takes its profile under the race detector; here the
# detector has its own check (go-race), so this one runs without it but
# with the same atomic counting mode, which parallel tests need.
#
# The script is run through bash by name: the sandbox has no
# /usr/bin/env, so its shebang cannot run there.
#
{
  mkGoDerivation,
}:

mkGoDerivation "stats-go-coverage" {
  command = ''
    go test -covermode=atomic -coverprofile=coverage.txt . ./gen
    bash scripts/check-coverage.sh coverage.txt
  '';
}
