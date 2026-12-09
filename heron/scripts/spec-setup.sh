#!/usr/bin/env bash
# Makes the spec package, the authoring guide's spec package, which the
# spec imports, and the spec's docs package, the site's tree, available at
# .heron/packages/, where the tree and the tests read them, before anything
# is checked.
#
#   scripts/spec-setup.sh            heron run setup: installs the packages
#                                    heron.lock pins, from the repository's
#                                    .cache/specs.git (scripts/specs)
#   HERON_SPECS_DIR=../specs/heron/spec scripts/spec-setup.sh
#                                    links the specs checkout's heron/spec,
#                                    authoring/spec and heron/docs in their
#                                    place instead, for local work and CI
#                                    against an unreleased spec
#
# With HERON_SPECS_DIR set, the Go tests read the packages from there too.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
pkgs=.heron/packages/github.com/aiviarium/specs
links=(heron/spec authoring/spec heron/docs)

if [ -n "${HERON_SPECS_DIR:-}" ]; then
  dir=$(cd "$HERON_SPECS_DIR" && pwd)
  [ -f "$dir/index.heron" ] || { echo "spec-setup: $dir has no index.heron" >&2; exit 1; }
  checkout=$(cd "$dir/../.." && pwd)
  for p in "${links[@]}"; do
    [ -f "$checkout/$p/index.heron" ] || { echo "spec-setup: $checkout has no $p/index.heron" >&2; exit 1; }
    # A link that already points there stays, so a reader in another
    # process never finds it missing.
    [ "$(readlink "$pkgs/$p" 2>/dev/null)" = "$checkout/$p" ] && continue
    mkdir -p "$(dirname "$pkgs/$p")"
    rm -rf "${pkgs:?}/$p"
    ln -s "$checkout/$p" "$pkgs/$p"
    echo "spec-setup: $pkgs/$p -> $checkout/$p"
  done
  exit 0
fi

# An earlier override's links are replaced by the pinned install.
for p in "${links[@]}"; do
  if [ -L "$pkgs/$p" ]; then rm "$pkgs/$p"; fi
done
bin=$root/.heron/bin
mkdir -p "$bin"
go build -o "$bin/heron" ./cmd/heron
# The pinned commits, from the repository's .cache/specs.git (scripts/specs).
eval "$("$root/../scripts/specs" env)"
"$bin/heron" run setup "$@"
