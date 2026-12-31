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

  # benchstat is not a stats package; it is the verdict tool the
  # perf-ab app and the benchstat check share.
  benchstat = import ./benchstat.nix {
    inherit
      pkgs
      versions
      ;
  };

  packages =
    import ./packages.nix {
      inherit mkGoDerivation;
    }
    // {
      inherit benchstat;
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
      benchstat
      ;
  };

  apps = import ./apps.nix {
    inherit
      pkgs
      lib
      versions
      benchstat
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
