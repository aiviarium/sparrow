#!/usr/bin/env bash
# Writes ../sparrow.views.sparrow, the interface document viewsiface embeds,
# from the spec's own contract (spec/sparrow/views/contract.heron) with
# `heron generate sparrow`. With --check it writes nothing and fails when the
# document is stale. HERON names a heron binary; otherwise the checkout's own
# is built (scripts/heron).
set -euo pipefail
root="$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
doc="$root/go/viewsiface/sparrow.views.sparrow"
heron="${HERON:-$root/scripts/heron}"
mkdir -p "$root/.cache"
tmp="$(mktemp -d "$root/.cache/viewsiface.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT
# The generator writes under its working directory, for every interface of the spec.
(cd "$tmp" && "$heron" generate -entry "$root/spec/sparrow/index.heron" sparrow >/dev/null)
out="$tmp/.heron/sparrow/sparrow.views.interface.sparrow"
if [ "${1:-}" = "--check" ]; then
  cmp -s "$out" "$doc" || { echo "stale: go/viewsiface/sparrow.views.sparrow: run go/viewsiface/heron/generate.sh" >&2; exit 1; }
else
  cp "$out" "$doc"
fi
