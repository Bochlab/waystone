#!/usr/bin/env bash
set -euo pipefail

if [[ $EUID != 0 || ! -d /run/systemd/system ]]; then
  echo "Run as root inside a systemd guest." >&2
  exit 1
fi
base=https://github.com/bochlab/waystone/releases
if [[ $# == 0 ]]; then
  url="$base/latest/download"
elif [[ $# == 1 && $1 =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  url="$base/download/$1"
else
  echo "Usage: waystone-update [vX.Y.Z]" >&2
  exit 1
fi
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64) arch=arm64 ;;
  *) echo "Unsupported Linux architecture" >&2; exit 1 ;;
esac

tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
archive=waystone_linux_${arch}.tar.gz
curl --proto '=https' -fsSLO --retry 3 "$url/$archive"
curl --proto '=https' -fsSLO --retry 3 "$url/checksums.txt"
awk -v file="$archive" '$2 == file' checksums.txt | sha256sum --check --strict -
tar --no-same-owner -xzf "$archive"
bash deploy/install.sh
