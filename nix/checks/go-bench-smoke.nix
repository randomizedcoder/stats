# nix/checks/go-bench-smoke.nix
#
# Every benchmark runs once.
#
# The benchmarks live in test files, so `go vet` compiles them and the
# lint check reads them, but no other check executes them: a cell that
# fails at run time (an index past its data, a size the tier dropped)
# is otherwise found only on a machine booked for measurement. Here
# every cell of both packages runs exactly once, at the dev tier's
# sizes (BENCH_MAX_N caps them; the million-element cells are the slow
# ones and exercise no other code path). How long a cell takes is not
# examined here, only that it completes.
#
{
  mkGoDerivation,
}:

mkGoDerivation "stats-go-bench-smoke" {
  env = {
    BENCH_MAX_N = "131072";
  };
  command = "go test . ./gen -run '^$' -bench . -benchtime 1x";
}
