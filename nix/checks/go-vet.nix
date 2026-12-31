# nix/checks/go-vet.nix
#
# `go vet ./...`
#
{
  mkGoDerivation,
}:

mkGoDerivation "stats-go-vet" {
  command = "go vet ./...";
}
