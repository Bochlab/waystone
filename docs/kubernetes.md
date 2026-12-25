# Kubernetes

You need Helm, `kubectl` and a cluster with a default StorageClass. Waystone runs as one pod with a small volume for its SQLite database.

## Install

1. Create a setup key. The first person to open Waystone must enter it, so nobody else can claim your installation.

   ```sh
   kubectl create namespace waystone
   kubectl -n waystone create secret generic waystone-secrets \
     --from-literal=WAYSTONE_SETUP_KEY="$(openssl rand -hex 24)"
   ```

2. Save this as `values.yaml`. Use your own domain, ingress class and TLS Secret.

   ```yaml
   baseURL: https://go.example.com
   setup:
     existingSecret: waystone-secrets
   ingress:
     enabled: true
     className: traefik
     host: go.example.com
     tlsSecret: waystone-tls
   persistence:
     size: 1Gi
   ```

3. Install Waystone.

   ```sh
   helm upgrade --install waystone \
     https://github.com/Bochlab/waystone/releases/download/v0.12.1/waystone-0.12.1.tgz \
     --namespace waystone --wait -f values.yaml
   ```

4. Read the key, open your domain and create an administrator. Then [connect your browser](browser.md).

   ```sh
   kubectl -n waystone get secret waystone-secrets \
     -o jsonpath='{.data.WAYSTONE_SETUP_KEY}' | base64 -d
   ```

**Just trying it?** Leave out the `ingress` part and `baseURL`. Run `kubectl -n waystone port-forward service/waystone 8080:80` and open <http://localhost:8080>.

## Upgrade

[Back up first](backup.md) and read the [release notes](https://github.com/Bochlab/waystone/releases/latest). Waystone is away for a few seconds during an upgrade.

**Helm.** Run the install command again with the new version in the address and the same `values.yaml`.

**Flux.** Change `tag` in the [GitRepository](#flux) and commit.

**Argo CD.** Change `targetRevision` in the [Application](#argo-cd), commit and sync.

To go back, use the old version number and [restore the backup](backup.md#kubernetes) you made with it.

## Install with GitOps

Create the namespace and the setup key first, as in step 1. Commit one of these files.

### Flux

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: GitRepository
metadata:
  name: waystone
  namespace: waystone
spec:
  interval: 1h
  url: https://github.com/Bochlab/waystone
  ref:
    tag: v0.12.1
---
apiVersion: helm.toolkit.fluxcd.io/v2
kind: HelmRelease
metadata:
  name: waystone
  namespace: waystone
spec:
  interval: 1h
  chart:
    spec:
      chart: ./charts/waystone
      sourceRef:
        kind: GitRepository
        name: waystone
  values:
    baseURL: https://go.example.com
    setup:
      existingSecret: waystone-secrets
```

Pause it with `flux suspend helmrelease waystone -n waystone` before you restore a backup.

### Argo CD

Use the [Application example](../deploy/examples/argocd.yaml). It pins a release in `targetRevision` and holds your values. If you turned on automatic sync, turn it off before you restore a backup.

## Gateway API

Use this instead of `ingress` in `values.yaml` if your cluster has a Gateway. The Gateway must allow routes from the `waystone` namespace.

```yaml
httpRoute:
  enabled: true
  host: go.example.com
  parentRefs:
    - name: shared-gateway
      namespace: networking
      sectionName: https
```

## More options

- **Single sign-on.** Follow the [sign-on guide](sso.md), which has the Helm values.
- **Shortcuts from your routes.** Turn on [discovery](discovery.md#kubernetes).
- **AI clients.** Set `mcp: true` and [connect a client](api.md#optional-mcp-server).
- **Storage.** Set `persistence.storageClass` before you install, or `persistence.existingClaim` to use a volume you already have. Uninstalling keeps the volume. Deleting the namespace can delete it.
- **PostgreSQL.** Put the connection address in a Secret under `WAYSTONE_DATABASE_URL` and set `postgres.existingSecret` to its name. Waystone then needs no volume. [Move existing shortcuts](backup.md#switch-between-sqlite-and-postgresql) with an export.
- **A changed Secret** takes effect after `kubectl -n waystone rollout restart deployment/waystone`.

The [example files](https://waystone.bochlab.dev/docs/examples/) cover Cilium, CloudNativePG, Infisical, Longhorn and Talos. The chart’s [values.yaml](https://github.com/Bochlab/waystone/blob/v0.12.1/charts/waystone/values.yaml) lists every setting. You can [check a chart’s origin](https://github.com/Bochlab/waystone/blob/main/SECURITY.md#verify-a-release) before you install it.

## If something goes wrong

```sh
kubectl -n waystone get pods,pvc
kubectl -n waystone logs deployment/waystone --tail=50
```

If the volume stays pending, check your StorageClass.
