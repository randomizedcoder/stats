# nix/checks/gofmt.nix
#
# `gofmt -l .` — fails on any unformatted file. gofmt ships in the go
# package's bin, which the sandbox already has on PATH.
#
{
  mkGoDerivation,
}:

mkGoDerivation "stats-gofmt" {
  command = ''
    unformatted=$(gofmt -l . 2>&1 || true)
    if [ -n "$unformatted" ]; then
      echo "gofmt: the following files are not formatted:" >&2
      echo "$unformatted" >&2
      exit 1
    fi
    echo "gofmt: all files formatted"
  '';
}
