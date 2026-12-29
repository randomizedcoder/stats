# nix/default.nix
#
# Aggregator. Returns the per-system attribute set consumed by flake.nix.
#
{
  pkgs,
  lib,
  src,
}:

let
  versions = import ./versions.nix { inherit pkgs; };

  # Shared sandbox runner for every Go check and the library package.
  mkGoDerivation = import ./lib/go-derivation.nix {
    inherit
      pkgs
      lib
      src
      ;
    go = versions.go;
  };

  packages = import ./packages.nix {
    inherit mkGoDerivation;
  };

  devShells.default = import ./devshell.nix {
    inherit
      pkgs
      versions
      ;
  };

  checks = import ./checks {
    inherit
      pkgs
      lib
      mkGoDerivation
      src
      versions
      ;
  };

  apps = import ./apps.nix {
    inherit
      pkgs
      lib
      versions
      ;
  };
in
{
  inherit
    packages
    devShells
    checks
    apps
    ;
}
