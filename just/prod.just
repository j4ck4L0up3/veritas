set working-directory := ".."

install:
  #/usr/bin/env bash
  set -euo pipefail
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  go build -trimpath -o "$tmp/veritas" ./cmd/veritas
  "$tmp/veritas" init
