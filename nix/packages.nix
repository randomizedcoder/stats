# nix/packages.nix
#
# The library package. A Go library has no binary to install; the package
# compiles the library to its archive (result/stats.a), which proves the
# module builds in the sandbox and gives downstream Nix builds something
# to depend on.
#
{
  mkGoDerivation,
}:

let
  stats = mkGoDerivation "stats" {
    command = ''
      mkdir -p $out
      go build -o $out/stats.a .
    '';
  };
in
{
  inherit stats;

  default = stats;
}
