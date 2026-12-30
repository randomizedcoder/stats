# nix/apps.nix
#
# Developer commands for the benchmark effort (design-benchmarks §7).
# All of them run against the checkout you invoke them from (the repo
# root), never against the read-only store source, so results land in
# docs/bench/runs/ in your tree.
#
#   nix run .#bench-gen-smoke   # fast validity pass (~10s), no output files
#   nix run .#bench-gen         # acceptance matrix -> docs/bench/runs/<date>-<host>/
#   nix run .#bench-gen-dev     # dev tier: count=5, 300ms, no 1M cells (~20 min); iterate on this
#   nix run .#sync-m5           # rsync the tree to the Apple Silicon box
#   nix run .#bench-m5          # sync-m5 + acceptance run there + pull results back
#   nix run .#sync-hp5          # rsync the tree to the idle x86_64 box
#   nix run .#bench-hp5         # sync-hp5 + dev-tier run there + pull results back
#
{
  pkgs,
  lib,
  versions,
}:

let
  goBin = versions.go;

  # Everything the run scripts call. The Linux-only tools (taskset,
  # uptime's procps) are guarded in-script too, so the same script runs
  # on aarch64-darwin.
  runtimeInputs = [
    goBin
    pkgs.coreutils
    pkgs.hostname
    pkgs.rsync
    pkgs.openssh
  ]
  ++ lib.optionals pkgs.stdenv.isLinux [
    pkgs.util-linux
    pkgs.procps
  ];

  mkBenchApp =
    name: text:
    pkgs.writeShellApplication {
      inherit name;
      inherit runtimeInputs;
      inherit text;
    };

  # Shared prelude: refuse to run outside a checkout, pin the toolchain
  # environment the same way the sandboxed checks do.
  benchPrelude = ''
    if [ ! -d ./gen ]; then
      echo "run from the repo root: no ./gen under $PWD" >&2
      exit 2
    fi
    export GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0
  '';

  # The acceptance matrix: build the test binary unpinned (so cold
  # compiles use every core), then run it pinned to one core with
  # GOMAXPROCS=1. taskset does not exist on darwin; there the
  # interleaved -test.count rounds absorb scheduler drift instead
  # (design-benchmarks §9). The bench pattern selects the suite(s).
  benchRun = benchPat: ''
    run_dir="docs/bench/runs/$(date +%Y%m%d-%H%M)-$(hostname -s)"
    mkdir -p "$run_dir"

    go version >"$run_dir/environment.txt"
    uname -a >>"$run_dir/environment.txt"
    if command -v uptime > /dev/null; then
      uptime >>"$run_dir/environment.txt" 2>&1
    fi
    if [ -n "''${BENCH_PHASE:-}" ]; then
      echo "phase: $BENCH_PHASE" >>"$run_dir/environment.txt"
    fi
    # The frequency governor of the pinned core is part of the
    # disclosed environment (design-benchmarks §6). Linux cpufreq
    # only; macOS has no such file and the line is simply absent.
    governor=/sys/devices/system/cpu/cpu0/cpufreq/scaling_governor
    if [ -r "$governor" ]; then
      echo "cpufreq governor (cpu0): $(cat "$governor")" >>"$run_dir/environment.txt"
    fi
    # The tier knobs are part of the record: a dev-tier run (count=3,
    # no 1M cells) is for iteration and must never be read as
    # acceptance data. environment.txt says which is which.
    count="''${BENCH_COUNT:-10}"
    benchtime="''${BENCH_BENCHTIME:-1s}"
    echo "tier: ''${BENCH_TIER:-acceptance}  count=$count  benchtime=$benchtime  max_n=''${BENCH_MAX_N:-none}  kendall_full=''${BENCH_KENDALL_FULL:-0}" >>"$run_dir/environment.txt"

    go build ./... 2> >(tee "$run_dir/build.txt" >&2)
    # Fail fast: a red test aborts the benchmark binary mid-run and
    # wastes the window, so run the suite here where the failure is
    # the whole output.
    go test ./gen/ -count=1
    go test -c -o "$run_dir/gen.test" ./gen/

    if command -v taskset > /dev/null; then
      runner=(taskset -c 0 "$run_dir/gen.test")
    else
      runner=("$run_dir/gen.test")
    fi

    "''${runner[@]}" \
      -test.run '^$' \
      -test.bench "${benchPat}" \
      -test.benchtime "$benchtime" \
      -test.count "$count" \
      -test.cpu 1 \
      -test.benchmem \
      | tee "$run_dir/bench.txt"
  '';
in
{
  bench-gen-smoke = {
    type = "app";
    program = "${mkBenchApp "bench-gen-smoke" ''
      ${benchPrelude}
      go test ./gen/ -run '^$' -bench . -benchtime 100ms -benchmem
    ''}/bin/bench-gen-smoke";
  };

  bench-gen = {
    type = "app";
    program = "${mkBenchApp "bench-gen" ''
      ${benchPrelude}
      ${benchRun "."}
    ''}/bin/bench-gen";
  };

  # Phase 4+6: Tier 3 suite, the case study, and the one-time
  # 12-type matrix — everything the suites 1-3 acceptance binaries
  # predate.
  bench-gen-t3 = {
    type = "app";
    program = "${mkBenchApp "bench-gen-t3" ''
      ${benchPrelude}
      export BENCH_PHASE="suites 4+6+matrix"
      ${benchRun "^(BenchmarkGen(Entropy|Sigmoid|SoftMax|Correlation|Spearman|KendallTau|AutoCorrelation|LinearRegression)|BenchmarkCaseStudy|BenchmarkMatrix)"}
    ''}/bin/bench-gen-t3";
  };

  # Phase 4+6 re-run arm: suite 4 minus KendallTau, the case
  # study, and the matrix. KendallTau's pre-fix gen[float64] delta
  # was already within noise (+1.1% at n=1M — the O(n^2) kernel
  # amortizes the conversions), so the conversion fixes cannot move
  # it; every other family's pre-fix numbers included the copies.
  # The original bench-gen-t3 pattern stays canonical for full
  # first runs (l's in-flight phase-4 run includes KendallTau).
  # Generic scoped runner for re-measurement passes: the pattern
  # comes from BENCH_PAT, so follow-up runs (results-phase*.md) can
  # target exactly the affected cells without one app per scope.
  # Example:
  #   BENCH_PAT='^BenchmarkGen(ChebyshevDistance|LinearRegression)' \
  #     nix run .#bench-gen-pat
  bench-gen-pat = {
    type = "app";
    program = "${mkBenchApp "bench-gen-pat" ''
      ${benchPrelude}
      if [ -z "''${BENCH_PAT:-}" ]; then
        echo "set BENCH_PAT to the benchmark pattern to run" >&2
        exit 2
      fi
      export BENCH_PHASE="scoped: $BENCH_PAT"
      ${benchRun "$BENCH_PAT"}
    ''}/bin/bench-gen-pat";
  };

  bench-gen-t3fix = {
    type = "app";
    program = "${mkBenchApp "bench-gen-t3fix" ''
      ${benchPrelude}
      export BENCH_PHASE="suites 4+6+matrix post-fix"
      ${benchRun "^(BenchmarkGen(Entropy|Sigmoid|SoftMax|Correlation|Spearman|AutoCorrelation|LinearRegression)|BenchmarkCaseStudy|BenchmarkMatrix)"}
    ''}/bin/bench-gen-t3fix";
  };

  # The dev tier: iterate in minutes, accept once. count=5, a
  # 300 ms benchtime and no 1M cells (BENCH_MAX_N=131072) cut suites
  # 1-4 plus the case study to roughly twenty minutes. count=5 is
  # the floor, not a convenience: benchstat's Mann-Whitney test
  # cannot reach p < 0.05 below four samples per side (three give
  # p = 0.10 at best, so every cell reads "~" no matter how large
  # the effect), and five give p = 0.008 for a clean separation.
  # Most of
  # a benchmark's wall time is the per-cell ramp-up Go does to find
  # b.N, paid once per cell per count — so the cell count and the
  # benchtime matter more than the count (measured on hp5: count=3
  # at 1 s took 48 min, of which 9 min were timed loops).
  # The dev tier detects changes of roughly ten percent and up; it
  # cannot establish a noise-tie (the acceptance gates need n=10 and
  # the 1M cells), and environment.txt labels it `tier: dev`.
  # For a single family, scope the pattern instead:
  #   BENCH_PAT='^BenchmarkGenMean' BENCH_COUNT=3 BENCH_MAX_N=131072 \
  #     nix run .#bench-gen-pat
  bench-gen-dev = {
    type = "app";
    program = "${mkBenchApp "bench-gen-dev" ''
      ${benchPrelude}
      export BENCH_TIER=dev
      export BENCH_COUNT="''${BENCH_COUNT:-5}"
      export BENCH_MAX_N="''${BENCH_MAX_N:-131072}"
      export BENCH_BENCHTIME="''${BENCH_BENCHTIME:-300ms}"
      export BENCH_PHASE="dev tier: suites 1-4 + case study"
      ${benchRun "^(BenchmarkGen|BenchmarkCaseStudy)"}
    ''}/bin/bench-gen-dev";
  };

  # Suite 3 alone — the post-fix re-run arm: the H4 fast-path and
  # monomorphic-loop changes only affect this suite's arms, so the
  # re-run measures exactly the affected cells (results-phase3.md).
  bench-gen-s3 = {
    type = "app";
    program = "${mkBenchApp "bench-gen-s3" ''
      ${benchPrelude}
      export BENCH_PHASE="suite-3 post-fix"
      ${benchRun "^BenchmarkGen(Mean|Variance|StandardDeviation|Covariance|WeightedMean|PercentileT2|Quartile|InterQuartileRange|Midhinge|Trimean|MedianAbsoluteDeviation)/"}
    ''}/bin/bench-gen-s3";
  };

  # Matrix only — the one-time 12-type record. Re-run in isolation
  # when its data generator changes (the first run's uint rows were
  # invalid: randValue lacked a uint case, so the data was all
  # zeros — see results-matrix.md).
  bench-gen-matrix = {
    type = "app";
    program = "${mkBenchApp "bench-gen-matrix" ''
      ${benchPrelude}
      export BENCH_PHASE="12-type matrix"
      ${benchRun "^BenchmarkMatrix"}
    ''}/bin/bench-gen-matrix";
  };

  sync-m5 = {
    type = "app";
    program = "${mkBenchApp "sync-m5" ''
      rsync -avz --delete \
        --exclude result \
        --exclude 'result-*' \
        --exclude docs/bench/runs \
        ./ dave-m5:Downloads/stats/
    ''}/bin/sync-m5";
  };

  # hp5 is a fourth environment: an idle x86_64-linux box (Ryzen 5
  # PRO 2400G, Zen 1 — an older core than l's Zen 3) for when l is
  # busy. Same sync discipline as m5.
  sync-hp5 = {
    type = "app";
    program = "${mkBenchApp "sync-hp5" ''
      rsync -avz --delete \
        --exclude result \
        --exclude 'result-*' \
        --exclude docs/bench/runs \
        ./ hp5:Downloads/stats/
    ''}/bin/sync-hp5";
  };

  # Sync hp5, run the dev tier there, pull the runs back. Override
  # the tier with the usual env knobs, e.g.
  #   BENCH_COUNT=10 BENCH_MAX_N=1048576 nix run .#bench-hp5
  bench-hp5 = {
    type = "app";
    program = "${mkBenchApp "bench-hp5" ''
      rsync -avz --delete \
        --exclude result \
        --exclude 'result-*' \
        --exclude docs/bench/runs \
        ./ hp5:Downloads/stats/

      ssh hp5 'cd Downloads/stats && nix run .#bench-gen-dev'

      # Pull the machine's raw runs back alongside local ones.
      rsync -avz hp5:Downloads/stats/docs/bench/runs/ ./docs/bench/runs/
    ''}/bin/bench-hp5";
  };

  bench-m5 = {
    type = "app";
    program = "${mkBenchApp "bench-m5" ''
      rsync -avz --delete \
        --exclude result \
        --exclude 'result-*' \
        --exclude docs/bench/runs \
        ./ dave-m5:Downloads/stats/

      ssh dave-m5 'cd Downloads/stats && nix run .#bench-gen'

      # Pull the machine's raw runs back alongside local ones.
      rsync -avz dave-m5:Downloads/stats/docs/bench/runs/ ./docs/bench/runs/
    ''}/bin/bench-m5";
  };
}
