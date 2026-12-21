#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

helm lint --strict charts/waystone

render() {
  helm template waystone charts/waystone "$@"
}

sqlite=$(render -f deploy/examples/longhorn.values.yaml -f deploy/examples/ingress.values.yaml)
grep -q 'kind: Ingress' <<<"$sqlite"
grep -q 'storageClassName: "longhorn"' <<<"$sqlite"
grep -q 'helm.sh/resource-policy: keep' <<<"$sqlite"

existing=$(render --set persistence.existingClaim=restored)
grep -q 'claimName: "restored"' <<<"$existing"
[[ "$existing" != *"kind: PersistentVolumeClaim"* ]]

postgres=$(render -f deploy/examples/cloudnativepg.values.yaml \
  -f deploy/examples/cilium.values.yaml -f deploy/examples/authentik.values.yaml)
grep -q 'kind: HTTPRoute' <<<"$postgres"
grep -q 'name: "waystone-db-app"' <<<"$postgres"
grep -q 'key: "WAYSTONE_OIDC_CLIENT_SECRET"' <<<"$postgres"
[[ "$postgres" != *"persistentVolumeClaim"* ]]

for invalid in oidc.enabled=true httpRoute.enabled=true,httpRoute.host=go.example.com ingress.enabled=true; do
  if render --set "$invalid" >/dev/null 2>&1; then
    echo "Unexpected success for $invalid" >&2
    exit 1
  fi
done
