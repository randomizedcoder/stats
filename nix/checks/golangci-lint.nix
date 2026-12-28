# nix/checks/golangci-lint.nix
#
# `golangci-lint run ./...` per the repo's .golangci.yml.
#
# The config is a version: "2" config, so the pinned golangci-lint
# (nix/versions.nix) must stay >= 2.0.
#
{
  mkGoDerivation,
  golangci-lint,
}:

mkGoDerivation "stats-golangci-lint" {
  extraInputs = [ golangci-lint ];
  command = "golangci-lint run ./...";
}
