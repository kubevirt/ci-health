#!/bin/sh
# Install the pinned PromQL test tool without adding Go module dependencies.
set -eu

destination=${1:?usage: install-promtool.sh DESTINATION_DIRECTORY}
version=3.5.5
platform="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$(uname -m)" in
    x86_64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) echo "unsupported architecture" >&2; exit 1 ;;
esac
case "$platform-$arch" in
    linux-amd64) checksum=64d0beab873272b861a91df41668bc852c7e2e5b23f75c16059fb15b5630c577 ;;
    linux-arm64) checksum=b4676dba3271deea2a92a3e85ac31cde67be707fdff54c5dbf48c9f2ecac5085 ;;
    darwin-amd64) checksum=f6c86defa025de8e5fd79bcf45a098b193aaca60164564d4cae897032c9943be ;;
    darwin-arm64) checksum=20543aaa193abfa8ecaa71a980f264f541bfffd138892edc9edc039afb17b812 ;;
    *) echo "unsupported platform: $platform" >&2; exit 1 ;;
esac

temporary=$(mktemp -d)
trap 'rm -rf "$temporary"' EXIT HUP INT TERM
archive="prometheus-$version.$platform-$arch"
curl -fsSL "https://github.com/prometheus/prometheus/releases/download/v$version/$archive.tar.gz" -o "$temporary/archive.tar.gz"
if command -v sha256sum >/dev/null 2>&1; then
    echo "$checksum  $temporary/archive.tar.gz" | sha256sum -c -
else
    echo "$checksum  $temporary/archive.tar.gz" | shasum -a 256 -c -
fi
tar -xzf "$temporary/archive.tar.gz" -C "$temporary" "$archive/promtool"
mkdir -p "$destination"
cp "$temporary/$archive/promtool" "$destination/promtool"
