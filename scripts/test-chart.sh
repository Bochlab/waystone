#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

helm lint --strict charts/waystone

render() {
  helm template waystone charts/waystone "$@"
}

sqlite=$(render -f deploy/examples/longhorn.values.yaml -f deploy/examples/ingress.values.yaml)
grep -q 'kind: Ingress' <<<"$sqlite"
grep -A1 'name: WAYSTONE_METRICS' <<<"$sqlite" | grep 'value: "false"' >/dev/null
grep -q 'name: WAYSTONE_ALLOWED_HOSTS' <<<"$sqlite"
grep -q 'value: "go.example.com"' <<<"$sqlite"
grep -q 'storageClassName: "longhorn"' <<<"$sqlite"
grep -q 'helm.sh/resource-policy: keep' <<<"$sqlite"
grep -q 'automountServiceAccountToken: false' <<<"$sqlite"
grep -q 'serviceAccountName: default' <<<"$sqlite"
[[ "$sqlite" != *"kind: Role"* && "$sqlite" != *"kind: ServiceAccount"* && "$sqlite" != *"WAYSTONE_KUBERNETES_"* ]]

# Older releases can omit the block entirely on helm upgrade --reuse-values.
legacy=$(render --set discovery=null,allowedHosts=null,trustedProxies=null,metrics=null)
grep -q 'serviceAccountName: default' <<<"$legacy"
grep -q 'automountServiceAccountToken: false' <<<"$legacy"

discovery=$(render -n shortcuts -f deploy/examples/discovery.values.yaml)
grep -q 'serviceAccountName: waystone-discovery' <<<"$discovery"
grep -q 'automountServiceAccountToken: true' <<<"$discovery"
grep -q 'value: "media,tools"' <<<"$discovery"
grep -q 'value: "ingresses,httproutes"' <<<"$discovery"
[[ $(grep -cx 'kind: Role' <<<"$discovery") == 2 ]]
[[ $(grep -cx 'kind: RoleBinding' <<<"$discovery") == 2 ]]
[[ $(grep -Fc 'verbs: ["list"]' <<<"$discovery") == 4 ]]
[[ "$discovery" != *ClusterRole* && "$discovery" != *traefik.io* && "$discovery" != *secrets* ]]

traefik=$(render --set 'discovery.namespaces={tools},discovery.resources={ingressroutes}')
grep -Fq 'apiGroups: ["traefik.io"]' <<<"$traefik"
grep -Fq 'resources: ["ingressroutes"]' <<<"$traefik"
grep -q 'value: "ingressroutes"' <<<"$traefik"
[[ $(grep -Fc 'verbs: ["list"]' <<<"$traefik") == 1 ]]

existing=$(render --set persistence.existingClaim=restored)
grep -q 'claimName: "restored"' <<<"$existing"
[[ "$existing" != *"kind: PersistentVolumeClaim"* ]]

postgres=$(render --set metrics=true -f deploy/examples/cloudnativepg.values.yaml \
  -f deploy/examples/cilium.values.yaml -f deploy/examples/authentik.values.yaml)
grep -q 'kind: HTTPRoute' <<<"$postgres"
grep -A1 'name: WAYSTONE_METRICS' <<<"$postgres" | grep 'value: "true"' >/dev/null
grep -q 'value: "go.example.com"' <<<"$postgres"
grep -q 'name: "waystone-db-app"' <<<"$postgres"
grep -q 'key: "WAYSTONE_OIDC_CLIENT_SECRET"' <<<"$postgres"
[[ "$postgres" != *"volumes:"* && "$postgres" != *WAYSTONE_OIDC_ADMIN_GROUP* ]]

keycloak=$(render -f deploy/examples/keycloak.values.yaml \
  --set 'oidc.adminGroup=waystone admins' --set 'allowedHosts={waystone,links.example.org}' --set 'trustedProxies={192.0.2.5/32,2001:db8::1/128}')
grep -q 'value: "https://id.example.com/realms/homelab"' <<<"$keycloak"
grep -A1 'name: WAYSTONE_OIDC_ADMIN_GROUP' <<<"$keycloak" | grep 'value: "waystone admins"' >/dev/null
grep -q 'value: "waystone,links.example.org"' <<<"$keycloak"
grep -q 'value: "192.0.2.5/32,2001:db8::1/128"' <<<"$keycloak"

for config in ingress cilium; do
  if render -f "deploy/examples/$config.values.yaml" --set-string setup.existingSecret= >/dev/null 2>&1; then
    echo "Exposed $config without a setup secret" >&2
    exit 1
  fi
done
for invalid in oidc.enabled=true httpRoute.enabled=true,httpRoute.host=go.example.com,setup.existingSecret=setup \
  ingress.enabled=true,setup.existingSecret=setup service.type=NodePort service.type=LoadBalancer \
  'discovery.namespaces={*}' 'discovery.namespaces={media,media}' 'discovery.namespaces=foo' \
  'discovery.namespaces={media},discovery.resources={secrets}' \
  'discovery.namespaces={media},discovery.resources={httproutes,httproutes}' \
  'discovery.namespaces={media},discovery.resources={}'; do
  if render --set "$invalid" >/dev/null 2>&1; then
    echo "Unexpected success for $invalid" >&2
    exit 1
  fi
done
