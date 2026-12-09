#!/usr/bin/env bash
# Writes ../sparrow.hub.admin.sparrow, the interface document adminiface
# embeds, from index.heron with `heron generate sparrow`. With --check it
# writes nothing and fails when the document is stale. HERON names a heron
# binary; otherwise the version below is built into .heron/bin.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
doc="$here/../sparrow.hub.admin.sparrow"
# heron is the checkout's own, built from heron/ (scripts/heron); HERON names another binary.
heron="${HERON:-$(git -C "$(dirname "$0")" rev-parse --show-toplevel)/scripts/heron}"
(cd "$here" && "$heron" generate sparrow >/dev/null)
out="$here/.heron/sparrow/sparrow.hub.admin.interface.sparrow"
if [ "${1:-}" = "--check" ]; then
  cmp -s "$out" "$doc" || { echo "stale: go/adminiface/sparrow.hub.admin.sparrow: run go/adminiface/heron/generate.sh" >&2; exit 1; }
else
  cp "$out" "$doc"
fi
