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
#   nix run .#perf-ab -- <rev>  # base revision vs working tree, benchstat verdict
#
{
  pkgs,
  lib,
  versions,
  benchstat,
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

  mkApp =
    name: inputs: text:
    pkgs.writeShellApplication {
      inherit name text;
      runtimeInputs = inputs;
    };

  mkBenchApp = name: text: mkApp name runtimeInputs text;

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
  # Base-versus-head A/B (design-perf §7.1). The base revision is
  # materialised with git archive in a temporary directory, every
  # gen/*_test.go that differs between it and the working tree is
  # copied across so both sides compile the same benchmark, and
  # benchstat decides:
  #
  #   nix run .#perf-ab -- <base-rev> ['<bench-regex>']
  #
  # The head side is the working tree, uncommitted changes included
  # — a prototype is measured before it is decided (design-perf §1)
  # — and the record says whether it was a committed tree. A machine
  # above 0.5 x threads of load is measured anyway but recorded as
  # not citable, and the app exits non-zero so a chain notices.
  # Knobs: BENCH_COUNT (default 10), BENCH_BENCHTIME (default 80ms).
  perf-ab = {
    type = "app";
    program = "${
      mkApp "perf-ab"
        (
          runtimeInputs
          ++ [
            pkgs.git
            pkgs.gnutar
            benchstat
          ]
        )
        ''
          ${benchPrelude}

          if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
            echo "usage: nix run .#perf-ab -- <base-rev> ['<bench-regex>']" >&2
            exit 2
          fi
          base=$1
          pat=''${2:-^BenchmarkMovingExtrema$}
          count="''${BENCH_COUNT:-10}"
          benchtime="''${BENCH_BENCHTIME:-80ms}"

          head=$(git rev-parse --short HEAD)
          if ! git cat-file -e "$base^{commit}"; then
            echo "unknown revision: $base" >&2
            exit 2
          fi

          # A load above 0.5 x threads means the machine is not idle
          # (docs/bench/load-audit.md). /proc/loadavg is Linux-only;
          # without it the run cannot be called clean.
          cores=$(nproc)
          load_now() {
            if [ -r /proc/loadavg ]; then
              cut -d' ' -f1 /proc/loadavg
            else
              echo unknown
            fi
          }
          load_clean() {
            local hundredths
            case "$1" in
              *[!0-9.]*) return 1 ;;
            esac
            hundredths=''${1/./}
            [ "$((10#$hundredths))" -le "$((50 * cores))" ]
          }
          clean=yes
          mark_load() {
            local now
            now=$(load_now)
            echo "load $1: $now ($cores cpus; idle means at most $((50 * cores / 100)).$((50 * cores % 100))" >>"$env_file"
            if ! load_clean "$now"; then
              clean=no
            fi
          }

          run_dir="docs/bench/runs/$(date +%Y%m%d-%H%M)-perf-''${pat//[^A-Za-z0-9]/}-$(hostname -s)"
          mkdir -p "$run_dir"
          env_file="$run_dir/environment.txt"
          go version >"$env_file"
          uname -a >>"$env_file"
          governor=/sys/devices/system/cpu/cpu0/cpufreq/scaling_governor
          if [ -r "$governor" ]; then
            echo "cpufreq governor (cpu0): $(cat "$governor")" >>"$env_file"
          fi
          echo "tier: base-vs-head  count=$count  benchtime=$benchtime  cpu=1" >>"$env_file"
          echo "base: $base  (git archive)" >>"$env_file"
          if [ -z "$(git status --porcelain -- gen go.mod)" ]; then
            echo "head: $head  (committed tree)" >>"$env_file"
          else
            echo "head: $head  (WORKING TREE WITH UNCOMMITTED CHANGES in gen/)" >>"$env_file"
            echo "head side is uncommitted:" >&2
            git status --short -- gen go.mod >&2
          fi
          echo "pattern: $pat" >>"$env_file"

          tmp=$(mktemp -d)
          trap 'rm -rf "$tmp"' EXIT
          git archive "$base" | tar -x -C "$tmp"
          # Same benchmark files on both sides: every gen test file that
          # differs from the base revision, tracked or not.
          {
            git diff --name-only "$base" -- 'gen/*_test.go'
            git ls-files --others --exclude-standard -- 'gen/*_test.go'
          } | while IFS= read -r f; do
            if [ -f "$f" ]; then
              cp "$f" "$tmp/$f"
            else
              rm -f "$tmp/$f"
            fi
          done

          run_side() {
            local tree=$1 out=$2
            mark_load "before $3"
            (cd "$tree" && go test ./gen/ -run '^$' -bench "$pat" -benchtime "$benchtime" \
              -count "$count" -cpu 1 -benchmem) >"$out"
            mark_load "after $3"
            if ! grep -q '^Benchmark' "$out"; then
              echo "no benchmark matched $pat in $3 ($tree)" >&2
              exit 1
            fi
          }
          base_out="$run_dir/base-$base.txt"
          head_out="$run_dir/head-$head.txt"
          run_side "$tmp" "$base_out" base
          run_side "$PWD" "$head_out" head
          echo "clean (every load reading idle): $clean" >>"$env_file"

          benchstat "$base_out" "$head_out" >"$run_dir/comparison.txt"
          cat "$run_dir/comparison.txt"
          echo "artifacts: $run_dir"
          if [ "$clean" != yes ]; then
            echo "NOT CITED: the machine was not idle throughout (see $env_file)" >&2
            exit 3
          fi
        ''
    }/bin/perf-ab";
  };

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
