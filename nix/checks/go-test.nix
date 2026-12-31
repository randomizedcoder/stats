# nix/checks/go-test.nix
#
# `go test ./...` — the full unit suite.
#
# GOCACHE is a fresh temp dir in the sandbox, so the test cache never
# masks a regression the way a developer's warm cache can.
#
{
  mkGoDerivation,
}:

mkGoDerivation "stats-go-test" {
  command = "go test ./...";
}
