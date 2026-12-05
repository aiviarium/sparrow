#!/usr/bin/env bash
# Writes ../sparrow.hub.admin.sparrow, the interface document adminiface
# embeds, from index.heron with `heron generate sparrow`. With --check it
# writes nothing and fails when the document is stale. HERON names a heron
# binary; otherwise the version below is built into .heron/bin.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
doc="$here/../sparrow.hub.admin.sparrow"
# heron is our own tool: pinned so that every checkout writes the same bytes.
version=52ef89776ae16f5e14670e163deed321117c0ef4
heron="${HERON:-}"
if [ -z "$heron" ]; then
  heron="$here/.heron/bin/heron"
  if [ ! -x "$heron" ] || [ "$(cat "$here/.heron/bin/version" 2>/dev/null)" != "$version" ]; then
    GOBIN="$here/.heron/bin" go install "github.com/aiviarium/heron/cmd/heron@$version"
    echo "$version" > "$here/.heron/bin/version"
  fi
fi
(cd "$here" && "$heron" generate sparrow >/dev/null)
out="$here/.heron/sparrow/sparrow.hub.admin.interface.sparrow"
if [ "${1:-}" = "--check" ]; then
  cmp -s "$out" "$doc" || { echo "stale: go/adminiface/sparrow.hub.admin.sparrow: run go/adminiface/heron/generate.sh" >&2; exit 1; }
else
  cp "$out" "$doc"
fi
