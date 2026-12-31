# nix/benchstat.nix
#
# benchstat, built from golang.org/x/perf at the commit pinned in
# versions.nix. It decides every base-versus-head comparison
# (design-perf §7.1), so it belongs in the flake: every benchmark
# machine then runs the same binary instead of whatever a
# hand-installed `go install` left behind.
#
{
  pkgs,
  versions,
}:

pkgs.buildGoModule {
  pname = "benchstat";
  inherit (versions.benchstat) version;

  src = pkgs.fetchFromGitHub {
    owner = "golang";
    repo = "perf";
    inherit (versions.benchstat) rev;
    hash = versions.benchstat.srcHash;
  };

  inherit (versions.benchstat) vendorHash;

  subPackages = [ "cmd/benchstat" ];

  # x/perf's own tests cover the whole module — the analysis tools
  # and the storage backends — and exercise nothing this package
  # installs. Whether benchstat works is checked by `nix flake
  # check` against a known comparison (nix/checks/default.nix).
  doCheck = false;
}
