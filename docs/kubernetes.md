# Install with Helm

Waystone runs as one pod behind a Service. The default install uses SQLite and a 1 GiB persistent volume. Use Helm 3 or 4 and `kubectl` with your existing cluster. You can use any Kubernetes distribution, storage provider and ingress controller.

## Try it privately

Confirm that `kubectl` points at the intended cluster and that a default StorageClass is available. If your cluster has other users, [protect first-run setup](#secrets-and-sso) **before installing**. The default ClusterIP Service can be reached by other pods.

Download the packaged chart and verify its checksum. The chart selects the matching Waystone image.

```sh
base=https://github.com/Bochlab/waystone/releases/download/v0.10.0
curl -fSLO "$base/waystone-0.10.0.tgz"
curl -fSLO "$base/checksums.txt"
awk '$2 == "waystone-0.10.0.tgz"' checksums.txt | sha256sum --check --strict -
```

```sh
helm upgrade --install waystone ./waystone-0.10.0.tgz \
  --namespace waystone --create-namespace --wait
kubectl -n waystone port-forward service/waystone 8080:80
```

Open [localhost:8080](http://localhost:8080) to create an administrator. Press Ctrl+C to stop forwarding. For permanent browser shortcuts, configure a stable HTTPS address.

## Compose a configuration

Save your choices in `values.yaml`. Use the same file for installation and upgrades. Keep credentials in Secrets.

```sh
helm upgrade --install waystone ./waystone-0.10.0.tgz \
  --namespace waystone --create-namespace --wait -f values.yaml
```

### Secrets and SSO

On a shared cluster, create the namespace and a Secret with a random `WAYSTONE_SETUP_KEY`. Use your secret manager or a private file with one `KEY=value` line per credential. Keep the file outside source control. Skip the first command if the namespace already exists.

```sh
kubectl create namespace waystone
kubectl -n waystone create secret generic waystone-secrets \
  --from-env-file="$HOME/waystone.env"
```

Reference it from `values.yaml` before the first install.

```yaml
setup:
  existingSecret: waystone-secrets
```

For optional administrator-only [operational metrics](https://waystone.bochlab.dev/api/get-metrics/), set `metrics: true`. No additional service or pod is required.

For [OIDC](sso.md), set `baseURL` to your HTTPS origin and set `oidc.enabled`, `oidc.issuer`, `oidc.clientID` and `oidc.existingSecret`. The default client secret key is `WAYSTONE_OIDC_CLIENT_SECRET`. Restart the pod when you rotate a Secret. Use the [Keycloak](../deploy/examples/keycloak.values.yaml) or [Authentik](../deploy/examples/authentik.values.yaml) values as examples for your issuer. The [optional Authentik blueprint](authentik.md#use-a-helm-blueprint) can register a client on the provider side.

### Ingress or Gateway API

The chart requires `setup.existingSecret` when enabling Ingress, HTTPRoute, NodePort or LoadBalancer, including on upgrades. Create the [setup Secret](#secrets-and-sso) first. The key protects first-run setup if the database is empty. Existing accounts keep working.

Pick the option your cluster already supports. Point DNS at your controller and replace the domain, certificate and listener names below. The chart adds the configured Ingress and HTTPRoute hostnames to Waystone's accepted names. List extra names in `allowedHosts` and, if needed, [proxy CIDRs](deployment.md#sign-in-limits-behind-a-proxy) in `trustedProxies`.

For an **Ingress**, supply a TLS Secret in the Waystone namespace. Set `ingress.className` if your cluster has no default class.

```yaml
baseURL: https://go.example.com
setup:
  existingSecret: waystone-secrets
ingress:
  enabled: true
  host: go.example.com
  tlsSecret: waystone-tls
```

For **Gateway API**, attach an HTTPRoute to an existing HTTPS listener. A Gateway in another namespace must allow routes from Waystone’s namespace. Include its namespace in the parent reference.

```yaml
baseURL: https://go.example.com
setup:
  existingSecret: waystone-secrets
httpRoute:
  enabled: true
  host: go.example.com
  parentRefs:
    - name: shared-gateway
      namespace: networking
      sectionName: https
```

### Discover shortcuts from routes

The default pod has no Kubernetes API token. To publish selected routes under `go`, [configure discovery](discovery.md#kubernetes) for specific namespaces. The chart creates a ServiceAccount and grants it `list` on the chosen route types in each namespace. Keep the [Cilium HTTPRoute or Traefik IngressRoute annotations](discovery.md#cilium-and-traefik-routes) in each app’s manifest.

### Storage and PostgreSQL

For **SQLite**, use the cluster default or set `persistence.storageClass` and `persistence.size` before installation. To reuse an existing writable volume, set `persistence.existingClaim`. The container runs as UID and GID 65532 and stores data in `/data/waystone`. The volume must support `fsGroup` or allow writes by that user.

For **PostgreSQL**, create a database and a role with permission to run schema migrations. Put the connection URL in a Secret. Setting `postgres.existingSecret` skips the SQLite claim. For untrusted networks, use verified TLS.

```yaml
postgres:
  existingSecret: waystone-database
  key: WAYSTONE_DATABASE_URL
```

Changing databases does not transfer data. [Back up and migrate first](backup.md). An empty database starts first-run setup again.

For a forgotten owner password use [local recovery in the running pod](backup.md#recover-the-local-owner).

## Check and upgrade

```sh
helm status waystone -n waystone
kubectl -n waystone get pods,svc,pvc
kubectl -n waystone logs deployment/waystone --tail=50
```

For a pending claim, check the StorageClass. For image pull failures, check registry access or override `image.repository` with a mirror of the same image. The pod uses `/healthz` and `/readyz` for health checks. Tune `resources` to fit your workload.

Before upgrading, [back up the database](backup.md#standalone-systemd-and-kubernetes). Verify the new chart archive and rerun the Helm command with the new filename and your values file. The single replica uses `Recreate`, so expect a brief interruption.

Helm keeps a chart-created claim on uninstall. On reinstall, set `persistence.existingClaim` to the retained claim name. Deleting the namespace or pruning resources through GitOps can still remove the volume.

## Optional integrations

Choose only the [examples](../deploy/examples) that fit your cluster. Apply manifests with `kubectl`. Pass `.values.yaml` files to Helm with `-f` after replacing example names and domains.

| Integration | Example |
| --- | --- |
| Ingress controller | [Ingress with TLS](../deploy/examples/ingress.values.yaml) |
| Shortcut discovery | [Select namespaces and route types](../deploy/examples/discovery.values.yaml) |
| Argo CD | [Application pinned to a release](../deploy/examples/argocd.yaml) |
| Authentik | [OIDC settings](../deploy/examples/authentik.values.yaml) |
| Keycloak | [OIDC settings](../deploy/examples/keycloak.values.yaml) |
| Cilium | [Gateway](../deploy/examples/cilium.yaml) and [HTTPRoute](../deploy/examples/cilium.values.yaml) |
| CloudNativePG | [Database cluster](../deploy/examples/cloudnativepg.yaml) and [generated Secret](../deploy/examples/cloudnativepg.values.yaml) |
| Infisical | [Managed Secret](../deploy/examples/infisical.yaml) |
| Longhorn | [StorageClass](../deploy/examples/longhorn.values.yaml) |
| Talos | [Namespace with restricted pod security](../deploy/examples/talos.yaml) |
