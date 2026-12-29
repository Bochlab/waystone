#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# shellcheck source=deploy/update.sh
source deploy/update.sh

# No network, systemd or real GitHub credentials needed.
gh() {
  case "$*" in
    'auth status --hostname github.com') [[ $scenario != signed-out ]] ;;
    'attestation verify --help') echo "$flags" ;;
    'attestation verify archive --repo Bochlab/waystone --source-ref refs/tags/v1.2.3 --signer-workflow Bochlab/waystone/.github/workflows/release.yml')
      checked=yes
      [[ $scenario != rejected ]] ;;
    *) echo "Unexpected gh arguments" >&2; exit 1 ;;
  esac
}

checked=no
scenario=signed-out
flags=''
verify_provenance archive v1.2.3
[[ $checked == no ]]
scenario=signed-in
for flags in '' '--signer-workflow' '--source-ref'; do
  if verify_provenance archive v1.2.3; then exit 1; fi
  [[ $checked == no ]]
done
flags='--signer-workflow --source-ref'
verify_provenance archive v1.2.3
[[ $checked == yes ]]
scenario=rejected
if verify_provenance archive v1.2.3; then exit 1; fi
