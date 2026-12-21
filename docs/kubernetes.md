# Install with Helm

Use this path if Kubernetes already runs in your lab. Waystone needs one pod and a Service. SQLite also needs a writable volume. There are no bundled database or ingress controllers.

## Try it privately

Use Helm 3 or 4 with a default StorageClass. Download the chart and `checksums.txt` from the [same release](https://github.com/Bochlab/waystone/releases/latest) and [verify the archive](deployment.md#standalone). The chart pins the matching container image.

```sh
helm upgrade --install waystone ./waystone-0.1.0.tgz \
  --namespace waystone --create-namespace --wait
kubectl -n waystone port-forward service/waystone 8080:80
```

Open <http://localhost:8080> and create an administrator. The default Service is ClusterIP. Other pods may be able to reach the setup page first. In a shared cluster, [create a setup Secret](#secrets-and-sso) before installing and pass `--set setup.existingSecret=waystone-secrets`.

If your nodes cannot pull from `ghcr.io`, [build the image](deployment.md#build-the-docker-image) for their architecture, push it to a registry they can reach with the same version tag and pass `--set image.repository=registry.example.com/waystone` to Helm.

The chart runs as UID and GID 65532, drops all capabilities, uses a read-only root filesystem and requests no Kubernetes API token. A filesystem volume must honor `fsGroup` or already allow writes by that user. The pod serves liveness on `/healthz` and readiness on `/readyz`. Adjust `resources` for your workload. Keep enough memory for password hashing.

## Compose a configuration

Run the following [examples](../deploy/examples) from a checkout of the matching release tag. They use the chart in `charts/waystone`. Apply plain manifests with `kubectl`. Pass files ending in `.values.yaml` to Helm with `-f`. Replace example domains, IDs and Secret names. Repeat your selected values files on each upgrade.

| Goal | Manifest to apply first | Helm values |
| --- | --- | --- |
| Talos with Longhorn | [Restricted namespace](../deploy/examples/talos.yaml) | [Longhorn](../deploy/examples/longhorn.values.yaml) |
| Ingress with TLS | Provision `waystone-tls` | [Ingress](../deploy/examples/ingress.values.yaml) |
| Cilium Gateway API | [Gateway](../deploy/examples/cilium.yaml) | [HTTPRoute](../deploy/examples/cilium.values.yaml) |
| External PostgreSQL | [CloudNativePG cluster](../deploy/examples/cloudnativepg.yaml) | [Database secret](../deploy/examples/cloudnativepg.values.yaml) |
| Single sign-on | Provision the client secret | [Authentik](../deploy/examples/authentik.values.yaml) |
| Managed secrets | [InfisicalStaticSecret](../deploy/examples/infisical.yaml) | Use matching Secret names and keys |
| GitOps | [Argo CD Application](../deploy/examples/argocd.yaml) | Values are inline |

### Secrets and SSO

If the namespace does not exist yet, run `kubectl create namespace waystone` or apply the [Talos namespace](../deploy/examples/talos.yaml). Create the Secrets there before installing the chart.

Keep secret values out of Helm values and Git. A private environment file outside your checkout can contain one `KEY=value` line per credential. For the ingress or gateway example include `WAYSTONE_SETUP_KEY` with a random value. For SSO add `WAYSTONE_OIDC_CLIENT_SECRET`.

```sh
kubectl -n waystone create secret generic waystone-secrets \
  --from-env-file="$HOME/waystone.env"
```

For Infisical, use the [current v1beta1 operator](https://infisical.com/docs/integrations/platforms/kubernetes/infisical-static-secret-crd) with an existing `InfisicalAuth` named `waystone-auth`. Limit its identity to the configured project and path. Put the same keys in that path, apply the example and wait for the native Secret. Restart the deployment after rotating environment-based credentials.

Set `baseURL` to the browser-visible HTTPS origin. Register `https://go.example.com/auth/callback` with the identity provider. Set `oidc.issuer` to the provider's exact issuer and `oidc.clientID` to your client ID. Add `-f deploy/examples/authentik.values.yaml` to the ingress or gateway install. See the [Authentik guide](authentik.md) for app settings and recovery.

### Talos, Longhorn and Cilium

For a new namespace on Talos, start with `kubectl apply -f deploy/examples/talos.yaml`. Waystone runs under the [restricted pod standard](https://kubernetes.io/docs/concepts/security/pod-security-standards/). Install your storage driver separately and check [Longhorn's Talos prerequisites](https://longhorn.io/docs/latest/advanced-resources/os-distro-specific/talos-linux-support/) for your engine and node images. Use the `longhorn` StorageClass for a single-writer volume.

For the [Cilium Gateway API](https://docs.cilium.io/en/stable/network/servicemesh/gateway-api/gateway-api/) example, install compatible Gateway API CRDs, enable the controller and provide an address for the gateway. Create a TLS certificate Secret called `waystone-tls` and the setup Secret above. Point DNS at the gateway address.

Use the Longhorn example for a new claim. An existing claim cannot switch StorageClass in place. To move data, [restore into a new PVC](backup.md#standalone-systemd-and-kubernetes) and use `persistence.existingClaim` instead.

```sh
kubectl apply -f deploy/examples/cilium.yaml
helm upgrade --install waystone ./charts/waystone -n waystone --wait \
  -f deploy/examples/longhorn.values.yaml -f deploy/examples/cilium.values.yaml
kubectl -n waystone describe httproute waystone
```

To attach to a shared gateway, omit the Gateway manifest and change `httpRoute.parentRefs` to the listener name, gateway name and namespace. Ensure the listener allows routes from Waystone's namespace. For an Ingress controller, select the matching class and use the ingress values instead.

### PostgreSQL and CloudNativePG

Set `postgres.existingSecret` to the name of a Secret with a valid, nonempty PostgreSQL URL in `WAYSTONE_DATABASE_URL`. Set `postgres.key` to use a different key. This selects PostgreSQL and skips SQLite storage. Use a dedicated database and a role that can migrate its schema.

For [CloudNativePG](https://cloudnative-pg.io/docs/), apply the example Cluster after installing the operator and wait until it is ready. It has one instance for a small lab. The chart reads `uri` from the generated `waystone-db-app` Secret. Review transport security for your network. Use a separately managed connection string with verified TLS for untrusted networks.

Changing the database setting does not copy data. Back up the old database first. Switching to an empty database opens first-run setup again.

### Argo CD and lifecycle

The Argo CD example pins a release tag. Review `targetRevision` before syncing. Create the Secret before syncing. The example leaves sync and pruning under your control.

SQLite data lives at `/data/waystone` on the PVC. Keep one replica and the `Recreate` strategy. Take a backup before upgrading. The [Helm keep annotation](https://helm.sh/docs/howto/charts_tips_and_tricks/#tell-helm-not-to-uninstall-a-resource) preserves a chart-created claim on Helm uninstall. Reuse a retained claim with `--set persistence.existingClaim=waystone`. Namespace deletion and external GitOps pruning can still remove storage. For independent lifecycle management, supply an existing claim from the start.
