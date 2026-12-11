#!/usr/bin/env bash
# Writes ../sparrow.files.sparrow, the interface document filesiface embeds,
# from the spec's own contract (spec/sparrow/files/contract.spar) with
# `heron generate sparrow`. With --check it writes nothing and fails when the
# document is stale. HERON names a heron binary; otherwise the checkout's own
# is built (scripts/heron).
set -euo pipefail
root="$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
doc="$root/go/filesiface/sparrow.files.sparrow"
heron="${HERON:-$root/scripts/heron}"
mkdir -p "$root/.cache"
tmp="$(mktemp -d "$root/.cache/filesiface.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT
# The generator writes under its working directory, for every interface of the spec.
(cd "$tmp" && "$heron" generate -entry "$root/spec/sparrow/index.spar" sparrow >/dev/null)
out="$tmp/.spar/sparrow/sparrow.files.interface.sparrow"
if [ "${1:-}" = "--check" ]; then
  cmp -s "$out" "$doc" || { echo "stale: go/filesiface/sparrow.files.sparrow: run go/filesiface/heron/generate.sh" >&2; exit 1; }
else
  cp "$out" "$doc"
fi
