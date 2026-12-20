#!/usr/bin/env bash
# Builds standalone potGen executables and release zips into dist/.
#   ./build.sh            vet, test, then build & zip all eight targets
#   ./build.sh --native   vet, test, then build & zip only for this machine
# Set VERSION=1.2.3 to stamp the version (default: git describe, or "dev").
set -euo pipefail
cd "$(dirname "$0")"

VERSION="${VERSION:-$(git describe --tags --always 2>/dev/null || echo dev)}"
MODULE="$(go list -m)"
WORD_FILES=(
  english_nouns.txt
  english_adjectives.txt
  english_verbs_ing.txt
  english_verbs_past.txt
)
TARGETS=(
  linux/amd64
  linux/arm64
  linux/386
  linux/arm
  windows/amd64
  windows/arm64
  darwin/amd64
  darwin/arm64
)
if [[ "${1:-}" == "--native" ]]; then
  TARGETS=("$(go env GOOS)/$(go env GOARCH)")
fi

echo "== go vet"
go vet ./...
echo "== go test"
go test ./...

rm -rf dist
mkdir -p dist

for t in "${TARGETS[@]}"; do
  os="${t%/*}"; arch="${t#*/}"; ext=""
  [[ "$os" == "windows" ]] && ext=".exe"

  pkg_name="potGen-${os}-${arch}"
  stage_dir="dist/${pkg_name}"
  bin_out="${stage_dir}/potGen${ext}"
  zip_out="${pkg_name}.zip"

  echo "== building ${pkg_name}"
  mkdir -p "$stage_dir"

  extra_env=()
  [[ "$arch" == "386" ]] && extra_env+=(GO386=softfloat)
  [[ "$arch" == "arm" ]] && extra_env+=(GOARM=6)

  env CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" "${extra_env[@]}" \
    go build -trimpath -ldflags "-s -w -X ${MODULE}/internal/app.Version=${VERSION}" -o "$bin_out" .

  # Copy required .txt files (and optional LICENSE/README) into staging folder
  cp "${WORD_FILES[@]}" "$stage_dir/"
  for doc in LICENSE LICENSE.txt README.md; do
    [[ -f "$doc" ]] && cp "$doc" "$stage_dir/"
  done

  # Create zip archive and clean up the staging folder
  ( cd dist && zip -rq "$zip_out" "$pkg_name" )
  rm -rf "$stage_dir"
done

# Generate checksums only for the final .zip archives
( cd dist && { sha256sum *.zip 2>/dev/null || shasum -a 256 *.zip; } > SHA256SUMS )
echo "== done: dist/ (version ${VERSION})"
