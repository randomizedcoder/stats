# nix/checks/nix-fmt.nix
#
# `nixfmt --check` over every *.nix in the repo.
#
{
  pkgs,
  lib,
  src,
  versions,
}:

pkgs.runCommand "stats-nix-fmt"
  {
    nativeBuildInputs = [
      versions.nixfmt
      pkgs.findutils
    ];
    inherit src;
  }
  ''
    set -euo pipefail
    cp -r $src/. ./stats && chmod -R +w ./stats
    cd ./stats
    bad=0
    while IFS= read -r f; do
      if ! nixfmt --check "$f" 2>/dev/null; then
        echo "nixfmt: not formatted: $f"
        bad=$((bad+1))
      fi
    done < <(find . -type f -name '*.nix')
    if [ "$bad" -gt 0 ]; then
      echo "nixfmt: $bad file(s) need formatting — run 'nixfmt **/*.nix'" >&2
      exit 1
    fi
    echo "nixfmt: all *.nix files formatted" > $out
  ''
