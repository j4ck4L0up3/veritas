set working-directory := ".."

install:
  #!/usr/bin/env sh
  set -eu
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT INT TERM
  echo "Building..."
  go build -trimpath -o "$tmp/veritas" ./cmd
  "$tmp/veritas" init 
