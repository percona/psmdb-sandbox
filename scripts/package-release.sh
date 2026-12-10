#!/usr/bin/env bash
# Build a PSMDB Sandbox release bundle: the UI binary plus the Terraform, Ansible, and script files it runs.
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: scripts/package-release.sh <version> <os> <arch> [output-dir]

Builds psmdb-sandbox_<version>_<os>_<arch>.tar.gz from the committed HEAD.
Supported targets: linux/amd64, linux/arm64, darwin/amd64, darwin/arm64.
The archive is written to output-dir (default: dist/).
EOF
}

if [[ $# -lt 3 || $# -gt 4 ]]; then
  usage >&2
  exit 2
fi

version=$1
goos=$2
goarch=$3
case "$goos/$goarch" in
  linux/amd64 | linux/arm64 | darwin/amd64 | darwin/arm64) ;;
  *)
    echo "unsupported target: $goos/$goarch" >&2
    exit 2
    ;;
esac

repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
out_dir=${4:-"$repo_root/dist"}
mkdir -p "$out_dir"
out_dir=$(cd -- "$out_dir" && pwd)

name="psmdb-sandbox_${version}_${goos}_${goarch}"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
bundle="$stage/psmdb-sandbox"
mkdir -p "$bundle"

git -C "$repo_root" archive --format=tar HEAD terraform ansible scripts docs README.md LICENSE |
  tar -x -C "$bundle"
mkdir -p "$stage/src"
git -C "$repo_root" archive --format=tar HEAD ui-go | tar -x -C "$stage/src"

(
  cd "$stage/src/ui-go"
  CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath \
    -ldflags "-s -w -X main.version=$version" \
    -o "$bundle/psmdb-sandbox" .
)

tar -C "$stage" -czf "$out_dir/$name.tar.gz" psmdb-sandbox
echo "$out_dir/$name.tar.gz"
