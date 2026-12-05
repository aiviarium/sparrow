#!/usr/bin/env bash
# Builds the release assets into dist/: sparrow-<os>-<arch>[.exe] for the five
# targets, release.json and SHA256SUMS. The release workflow and the
# rehearsal run this same script.
#
#   scripts/dist.sh [VERSION]    VERSION is the tag without its v, e.g. 0.1.0.
#                                Unset, binaries report 0.0.0-dev+<commit>.
set -euo pipefail

version="${1:-}"
root="$(cd "$(dirname "$0")/.." && pwd)"
out="$root/dist"
mkdir -p "$out"
find "$out" -mindepth 1 -maxdepth 1 -type f -delete

flags="-X main.commit=$(git -C "$root" rev-parse HEAD)"
[ -n "$version" ] && flags="$flags -X main.version=$version"

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64; do
  os="${target%/*}"
  arch="${target#*/}"
  ext=""
  [ "$os" = windows ] && ext=".exe"
  (cd "$root/go" && CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
    go build -trimpath -ldflags "$flags" -o "$out/sparrow-$os-$arch$ext" ./cmd/sparrow)
done

# release.json is made by the built linux/amd64 binary, so the file and the
# binary cannot disagree.
"$out/sparrow-linux-amd64" version --json > "$out/release.json"

# One SHA256SUMS covers every asset, release.json included.
(cd "$out" && sha256sum -- * > SHA256SUMS)
