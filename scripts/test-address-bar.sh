#!/usr/bin/env bash
# Type into the real address bars of Chrome, Edge, Brave and Firefox. See CONTRIBUTING.md.
# Build ./waystone and run `npm ci` in e2e first.
# Pass browser names to check only those, for example: scripts/test-address-bar.sh firefox
set -euo pipefail

cd "$(dirname "$0")/.."
if (( ! $# )); then set -- chrome edge brave firefox; fi
# Rebuild the browser layer every time so that the check uses today's versions.
docker build -q --no-cache-filter browsers -t waystone-address-bar e2e/address-bar >/dev/null

# Each browser gets its own display and its own Waystone, so they can run side by side.
# Loopback is the only network. Nothing typed here can reach another site.
jobs=()
for browser in "$@"; do
  docker run --rm --network none --init --shm-size 1g --cpus 4 --memory 4g \
    -v "$PWD/waystone:/app/waystone:ro" -v "$PWD/e2e:/app/e2e:ro" waystone-address-bar \
    xvfb-run -a -s '-screen 0 1400x900x24' sh -c 'openbox 2>/dev/null & exec node address-bar.mjs "$1"' sh "$browser" &
  jobs+=($!)
done
result=0
for job in "${jobs[@]}"; do wait "$job" || result=1; done
exit "$result"
