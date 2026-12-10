#!/usr/bin/env bash
# Writes ../sparrow.web.assets.sparrow, the facet definition assets embeds,
# from the spec's own contract (spec/sparrow/assets.heron) with
# `heron generate sparrow`. With --check it writes nothing and fails when the
# document is stale. HERON names a heron binary; otherwise the checkout's own
# is built (scripts/heron).
set -euo pipefail
root="$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
doc="$root/go/assets/sparrow.web.assets.sparrow"
heron="${HERON:-$root/scripts/heron}"
mkdir -p "$root/.cache"
tmp="$(mktemp -d "$root/.cache/assets.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT
# The generator writes under its working directory, for every interface of the spec.
(cd "$tmp" && "$heron" generate -entry "$root/spec/sparrow/index.heron" sparrow >/dev/null)
out="$tmp/.heron/sparrow/sparrow.web.assets.sparrow"
if [ "${1:-}" = "--check" ]; then
  cmp -s "$out" "$doc" || { echo "stale: go/assets/sparrow.web.assets.sparrow: run go/assets/heron/generate.sh" >&2; exit 1; }
else
  cp "$out" "$doc"
fi
