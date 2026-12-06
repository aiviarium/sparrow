#!/usr/bin/env bash
# Builds the release assets into dist/: sparrow-<os>-<arch>[.exe] for the five
# targets, one <name>-VERSION.tgz per publishable package under packages/,
# release.json and SHA256SUMS. The release workflow and the
# rehearsal run this same script.
#
#   scripts/dist.sh [VERSION]    VERSION is the tag without its v, e.g. 0.1.0.
#                                Unset, binaries report 0.0.0-dev+<commit> and
#                                the tarballs are versioned 0.0.0-dev.
#                                DEV_SHA set (a dev build, for the rolling
#                                prerelease of main) versions the packages
#                                0.0.0-dev.<sha>, names the tarballs
#                                <package>-<sha>.tgz and points a package at
#                                its sibling's tarball in the same dev
#                                prerelease instead of vX.Y.Z's.
#                                Needs `npm ci` to have run at the repository root.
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

# The JS packages ship as tarballs, not on a registry, so a package that
# depends on another one here cannot resolve it by name (bun ignores
# bundleDependencies in a tarball). Each is packed from a staging copy: its
# version is set to VERSION, and its dependencies on the other packages point
# at those packages' tarballs in the same release. The committed package.json
# files never change. SPARROW_RELEASES_URL replaces the release base URL, to
# try the tarballs against a local server before a release exists.
tgz_version="${version:-0.0.0-dev}"
# A dev build (DEV_SHA) names the tarballs with the stamp and points the
# packages at their sibling's tarball in the dev prerelease; the binaries
# keep the untagged version.
tgz_stamp="$tgz_version"
if [ -n "${DEV_SHA:-}" ]; then
  tgz_version="0.0.0-dev.$DEV_SHA"
  tgz_stamp="$DEV_SHA"
fi
releases="${SPARROW_RELEASES_URL:-https://github.com/aiviarium/sparrow/releases/download}"
(cd "$root" && npm run build --workspaces --if-present)
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
pkgs=()
for pkgdir in "$root"/packages/*/; do
  node -e 'process.exit(require(process.argv[1] + "package.json").private ? 1 : 0)' "$pkgdir" || continue
  name="$(basename "$pkgdir")"
  pkgs+=("$name")
  mkdir -p "$stage/$name"
  (cd "$pkgdir" && tar --exclude=node_modules -cf - .) | tar -xf - -C "$stage/$name"
done
# Rewrites each staged package.json: version, own dependencies as release
# URLs, no devDependencies or scripts.
node -e '
  const fs = require("fs");
  const [stageDir, version, releases, devsha, ...dirs] = process.argv.slice(1);
  const read = (d) => JSON.parse(fs.readFileSync(`${stageDir}/${d}/package.json`, "utf8"));
  const byName = new Map(dirs.map((d) => [read(d).name, d]));
  for (const d of dirs) {
    const p = read(d);
    p.version = version;
    const tag = devsha ? "dev" : `v${version}`;
    const suffix = devsha || version;
    for (const dep of Object.keys(p.dependencies || {})) {
      if (byName.has(dep)) p.dependencies[dep] = `${releases}/${tag}/${dep.replace(/^@[^/]+\//, "")}-${suffix}.tgz`;
    }
    delete p.devDependencies;
    delete p.scripts;
    fs.writeFileSync(`${stageDir}/${d}/package.json`, JSON.stringify(p, null, 2) + "\n");
  }
' "$stage" "$tgz_version" "$releases" "${DEV_SHA:-}" "${pkgs[@]}"
for name in "${pkgs[@]}"; do
  # npm names the file aiviarium-sparrow-X.tgz; the release names it sparrow-X.tgz.
  packed="$(cd "$stage/$name" && npm pack --silent --pack-destination "$stage" | tail -n 1)"
  pkgname="$(node -p 'require(process.argv[1]).name.replace(/^@[^/]+\//, "")' "$stage/$name/package.json")"
  mv "$stage/$packed" "$out/$pkgname-$tgz_stamp.tgz"
done

# release.json is made by the built linux/amd64 binary, so the file and the
# binary cannot disagree.
"$out/sparrow-linux-amd64" version --json > "$out/release.json"

# One SHA256SUMS covers every asset, release.json included.
(cd "$out" && sha256sum -- * > SHA256SUMS)
