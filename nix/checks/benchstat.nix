# nix/checks/benchstat.nix
#
# benchstat runs, and its output format is the one the perf-ab app
# and every results write-up quote: on a hand-made pair of benchmark
# files whose slow cell doubles and whose fast cell does not move, it
# must print "+100.00%" at p = 0.002 (six samples a side, complete
# separation) and "~" for the unchanged cell.
#
{
  lib,
  pkgs,
  benchstat,
}:

let
  # Six identical samples a side: enough for the exact Mann-Whitney
  # test to reach p = 0.002 on a clean separation.
  lines = prefix: slow: lib.concatStringsSep "" (lib.replicate 6 "${prefix}   100   ${slow} ns/op\n");
  base = pkgs.writeText "benchstat-check-base.txt" (
    lines "BenchmarkExample/fast-8" "100" + lines "BenchmarkExample/slow-8" "200"
  );
  head = pkgs.writeText "benchstat-check-head.txt" (
    lines "BenchmarkExample/fast-8" "100" + lines "BenchmarkExample/slow-8" "400"
  );
in
pkgs.runCommand "stats-benchstat-check" { nativeBuildInputs = [ benchstat ]; } ''
  export HOME=$TMPDIR
  benchstat ${base} ${head} > out.txt
  grep -F 'Example/fast-8' out.txt | grep -F '~ (p=1.000 n=6)' > /dev/null
  grep -F 'Example/slow-8' out.txt | grep -F '+100.00% (p=0.002 n=6)' > /dev/null
  touch $out
''
