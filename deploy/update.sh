#!/usr/bin/env bash
verify_provenance() {
  local archive=$1 tag=$2 help
  if ! command -v gh >/dev/null || ! gh auth status --hostname github.com >/dev/null 2>&1; then
    echo "Checksum verified. To check provenance too, install GitHub CLI 2.68.0 or newer and sign in to github.com." >&2
    return 0
  fi
  # A signed-in CLI may have the subcommand but lack one of the required checks.
  if ! help=$(gh attestation verify --help 2>/dev/null) ||
    [[ $help != *--source-ref* || $help != *--signer-workflow* ]]; then
    echo "Cannot verify the release tag and workflow. Upgrade GitHub CLI to 2.68.0 or newer and retry." >&2
    return 1
  fi
  gh attestation verify "$archive" --repo Bochlab/waystone --source-ref "refs/tags/$tag" \
    --signer-workflow Bochlab/waystone/.github/workflows/release.yml
}

# The offline test sources only the verification function.
if [[ ${BASH_SOURCE[0]} != "$0" ]]; then return; fi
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
verify_provenance "$archive" "$1"
tar --no-same-owner -xzf "$archive"
bash deploy/install.sh
