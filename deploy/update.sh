#!/usr/bin/env bash
set -euo pipefail

if [[ $EUID != 0 || ! -d /run/systemd/system ]]; then
  echo "Run as root inside a systemd guest." >&2
  exit 1
fi
base=https://github.com/bochlab/waystone/releases
if [[ $# == 0 ]]; then
  # Pin both downloads and the provenance check to the same release.
  release=$(curl --proto '=https' -fsSIL --retry 3 -o /dev/null -w '%{url_effective}' "$base/latest")
  set -- "${release##*/}"
fi
if [[ $# != 1 || ! $1 =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Usage: waystone-update [vX.Y.Z]" >&2
  exit 1
fi
url="$base/download/$1"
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
# Debian's own GitHub CLI is too old for this, and it only works when signed in.
if gh attestation verify --help >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
  gh attestation verify "$archive" --repo Bochlab/waystone --source-ref "refs/tags/$1" \
    --signer-workflow Bochlab/waystone/.github/workflows/release.yml
else
  echo "Checksum verified. Skipping the provenance check: it needs GitHub CLI 2.49 or newer, signed in." >&2
  echo "See https://github.com/Bochlab/waystone/blob/main/SECURITY.md#verify-a-release" >&2
fi
tar --no-same-owner -xzf "$archive"
bash deploy/install.sh
