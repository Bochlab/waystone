# Install with Helm

Use this path if Kubernetes already runs in your lab. Waystone needs one pod and a Service. SQLite also needs a writable volume. There are no bundled database or ingress controllers.

## Try it privately

From the repository root, use Helm 3 or 4 and a cluster with a default StorageClass. Before the first release, use a [source-built image](deployment.md#docker-from-source) available to your nodes. For example, with an existing local kind test cluster, run `docker build -t waystone:local .` then `kind load docker-image waystone:local --name YOUR_TEST_CLUSTER`. On a remote cluster, set `image.repository` and `image.tag` to your own registry image instead.

```sh
helm upgrade --install waystone ./charts/waystone \
  --set image.repository=waystone,image.tag=local \
  --namespace waystone --create-namespace --wait
kubectl -n waystone port-forward service/waystone 8080:80
```

Open <http://localhost:8080> and create a local administrator. The Service is ClusterIP by default. Other pods may be able to reach it before you finish setup. Use a setup key in a shared cluster. Keep the image overrides on upgrades. Once the corresponding GHCR image is published, you can omit them and use the [chart defaults](../charts/waystone/values.yaml).

The chart runs as UID and GID 65532, drops all capabilities, uses a read-only root filesystem and requests no Kubernetes API token. A filesystem volume must honor `fsGroup` or already allow writes by that user. The pod serves liveness on `/healthz` and readiness on `/readyz`. Adjust `resources` for your workload. Keep enough memory for password hashing.

## Compose a configuration

The [examples](../deploy/examples) are independent. Apply plain manifests with `kubectl`. Pass files ending in `.values.yaml` to Helm with `-f`. Replace example domains, IDs and Secret names. Repeat your selected values files on each upgrade.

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

Create named Secrets in the same namespace as the release. Keep secret values out of Helm values and Git. A private environment file outside your checkout can contain one `KEY=value` line per credential. For the ingress or gateway example include `WAYSTONE_SETUP_KEY` with a random value. For SSO add `WAYSTONE_OIDC_CLIENT_SECRET`.

```sh
kubectl -n waystone create secret generic waystone-secrets \
  --from-env-file="$HOME/waystone.env"
```

For Infisical, use the [current v1beta1 operator](https://infisical.com/docs/integrations/platforms/kubernetes/infisical-static-secret-crd) with an existing `InfisicalAuth` named `waystone-auth`. Limit its identity to the configured project and path. Put the same keys in that path, apply the example and wait for the native Secret. Restart the deployment after rotating environment-based credentials.

Set `baseURL` to the browser-visible HTTPS origin. Register `https://go.example.com/auth/callback` with the identity provider. Set `oidc.issuer` to the provider's exact issuer and `oidc.clientID` to your client ID. Add `-f deploy/examples/authentik.values.yaml` to the ingress or gateway install. See the [Authentik guide](authentik.md) for app settings and recovery.

### Talos, Longhorn and Cilium

For a new namespace on Talos, start with `kubectl apply -f deploy/examples/talos.yaml`. Waystone runs under the [restricted pod standard](https://kubernetes.io/docs/concepts/security/pod-security-standards/). Install your storage driver separately and check [Longhorn's Talos prerequisites](https://longhorn.io/docs/latest/advanced-resources/os-distro-specific/talos-linux-support/) for your engine and node images. Use the `longhorn` StorageClass for a single-writer volume.

For the [Cilium Gateway API](https://docs.cilium.io/en/stable/network/servicemesh/gateway-api/gateway-api/) example, install compatible Gateway API CRDs, enable the controller and provide an address for the gateway. Create a TLS certificate Secret called `waystone-tls` and the setup Secret above. Point DNS at the gateway address.

Set `IMAGE_REPOSITORY` and `IMAGE_TAG` to the source-built image available to your nodes. Use the Longhorn example for a new claim. An existing claim cannot switch StorageClass in place. To move data, [restore into a new PVC](backup.md#standalone-systemd-and-kubernetes) and use `persistence.existingClaim` instead.

```sh
kubectl apply -f deploy/examples/cilium.yaml
helm upgrade --install waystone ./charts/waystone -n waystone --wait \
  --set-string image.repository="${IMAGE_REPOSITORY:?}",image.tag="${IMAGE_TAG:?}" \
  -f deploy/examples/longhorn.values.yaml -f deploy/examples/cilium.values.yaml
kubectl -n waystone describe httproute waystone
```

To attach to a shared gateway, omit the Gateway manifest and change `httpRoute.parentRefs` to the listener name, gateway name and namespace. Ensure the listener allows routes from Waystone's namespace. For an Ingress controller, select the matching class and use the ingress values instead.

### PostgreSQL and CloudNativePG

Set `postgres.existingSecret` to the name of a Secret with a valid, nonempty PostgreSQL URL in `WAYSTONE_DATABASE_URL`. Set `postgres.key` to use a different key. This selects PostgreSQL and skips SQLite storage. Use a dedicated database and a role that can migrate its schema.

For [CloudNativePG](https://cloudnative-pg.io/docs/), apply the example Cluster after installing the operator and wait until it is ready. It has one instance for a small lab. The chart reads `uri` from the generated `waystone-db-app` Secret. Review transport security for your network. Use a separately managed connection string with verified TLS for untrusted networks.

Changing the database setting does not copy data. Back up the old database first. Switching to an empty database opens first-run setup again.

### Argo CD and lifecycle

The Argo CD example references a release tag. Set `targetRevision` to an existing, reviewed tag or commit and configure an available image. Create the Secret before syncing. The example leaves sync and pruning under your control.

SQLite data lives at `/data/waystone` on the PVC. Keep one replica and the `Recreate` strategy. Take a backup before upgrading. The [Helm keep annotation](https://helm.sh/docs/howto/charts_tips_and_tricks/#tell-helm-not-to-uninstall-a-resource) preserves a chart-created claim on Helm uninstall. Reuse a retained claim with `--set persistence.existingClaim=waystone`. Namespace deletion and external GitOps pruning can still remove storage. For independent lifecycle management, supply an existing claim from the start.

To check a change locally, run `deploy/test-chart.sh` and inspect `helm template waystone ./charts/waystone -f your.values.yaml`.

## Verification scope

Local testing used Helm 3 and 4 for rendering, plus two disposable Kubernetes clusters.

- On kind with Kubernetes 1.37, checks covered the restricted namespace, SQLite upgrade and retained claim reinstall, external PostgreSQL 18, CloudNativePG 1.31 with PostgreSQL 19, and HTTPS traffic through Traefik Ingress and HTTPRoute. The Kubernetes API admitted the Cilium Gateway manifest. The routing test used Traefik's own Gateway class and listener port.
- On two Docker-provisioned Talos 1.14.8 nodes with Kubernetes 1.37.1, checks covered restricted pods, setup, alias resolution, Helm upgrades, SQLite persistence and CloudNativePG 1.31 with PostgreSQL 19. The lab used local-path provisioner 0.0.35. Service DNS worked after enabling `nftables.masqueradeAll` on its kube-proxy. Only the test worker used an adjusted free-space threshold. These settings were specific to the disposable Docker environment.

Verify the Cilium, Longhorn, Argo CD and Infisical controllers separately in your environment.
