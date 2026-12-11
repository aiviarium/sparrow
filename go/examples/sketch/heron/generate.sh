#!/usr/bin/env bash
# Writes ../acme.sketch.sparrow, the facet definition the example embeds, from
# index.spar with `heron generate sparrow`. With --check it writes nothing and
# fails when the document is stale. HERON names a heron binary; otherwise the
# checkout's own is built (scripts/heron).
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
doc="$here/../acme.sketch.sparrow"
heron="${HERON:-$(git -C "$here" rev-parse --show-toplevel)/scripts/heron}"
(cd "$here" && "$heron" generate sparrow >/dev/null)
out="$here/.spar/sparrow/acme.sketch.sparrow"
if [ "${1:-}" = "--check" ]; then
  cmp -s "$out" "$doc" || { echo "stale: go/examples/sketch/acme.sketch.sparrow: run go/examples/sketch/heron/generate.sh" >&2; exit 1; }
else
  cp "$out" "$doc"
fi
