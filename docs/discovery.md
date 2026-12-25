# Automatic discovery

Give your photo service the keyword `photos`. Waystone adds `go photos` to the shared directory and follows address changes the next time it reads your deployment. Set up [the browser entry for go](browser.md) once.

![Waystone directory with three Docker shortcuts and Immich marked as a favorite](assets/discovery.webp)

Discovery is off by default. Administrators can copy annotations or labels from **Settings → Discovery** before enabling [Kubernetes](#kubernetes) or [Docker Compose](#docker-compose). Each service needs an explicit Waystone keyword. The first sync runs at startup, then once a minute.

Discovered shortcuts use [automatic icons](shortcuts.md#choose-an-icon). A service named `Immich` or a host such as `immich.example.com` gets the Immich logo without extra configuration. To choose another, name a bundled icon in the [service metadata](#reuse-existing-metadata). Docker and Kubernetes remain responsible for the entry. The editor, API and MCP cannot override its icon.

**Using GitOps?** Commit the keyword alongside the app’s existing [route annotations](#cilium-and-traefik-routes) or [Traefik labels](#traefik-labels). Your deployment tool applies the change. Waystone reads the running containers and routes, so it needs no access to Git. Remove the keyword to retire the shortcut on the next successful sync.

**Choose trusted sources.** Anyone who can change the selected routes or container labels can publish shared destinations. These links also work for anonymous visitors if you allow anonymous resolution. Keep credentials out of labels, annotations and URLs.

## Kubernetes

Start with the [Helm chart](kubernetes.md). Add the following to your existing values file, selecting only namespaces and route types you use. The namespaces must already exist.

```yaml
discovery:
  namespaces: [media, tools]
  resources: [ingresses, httproutes]
```

Run your [usual Helm upgrade](kubernetes.md#compose-a-configuration) with the updated file. The chart gives a dedicated ServiceAccount permission to list the selected types in those namespaces. The list includes unmarked routes. No cluster-wide role or Secret access is required.

| Resource | Where to put the annotation |
| --- | --- |
| `ingresses` | An Ingress using `networking.k8s.io/v1`. This is the default. |
| `httproutes` | A Gateway API v1 HTTPRoute, including routes served by Cilium |
| `ingressroutes` | A Traefik `traefik.io/v1alpha1` IngressRoute |

Choose `httproutes` or `ingressroutes` only when those APIs are installed. Using only Gateway API? Set `resources: [httproutes]`.

For example, mark an existing HTTPRoute called `immich` in the `media` namespace. Use `ingress` or `ingressroute` instead if that is how you expose the app.

```sh
kubectl annotate -n media httproute immich \
  waystone.bochlab.dev/keyword=photos \
  waystone.bochlab.dev/name=Immich \
  waystone.bochlab.dev/category=Media --overwrite
```

### Cilium and Traefik routes

Merge the annotations into the app’s existing route. For a [Cilium Gateway](https://docs.cilium.io/en/stable/network/servicemesh/gateway-api/gateway-api/), put them on the **HTTPRoute**. This example uses an existing HTTPS listener on a Gateway named `media` in the same namespace. A single hostname at the root path gives `go photos` the address `https://photos.example.com`.

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: immich
  namespace: media
  annotations:
    waystone.bochlab.dev/keyword: photos
    waystone.bochlab.dev/name: Immich
    waystone.bochlab.dev/category: Media
spec:
  parentRefs: [{name: media, sectionName: https}]
  hostnames: [photos.example.com]
  rules:
    - backendRefs: [{name: immich, port: 80}]
```

For [Traefik IngressRoute](https://doc.traefik.io/traefik/reference/routing-configuration/kubernetes/crd/http/ingressroute/), include `ingressroutes` in `discovery.resources`. This example registers `go docs` using the existing TLS router. A standard Ingress uses the same annotations with `ingresses` enabled.

```yaml
apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: paperless
  namespace: tools
  annotations:
    waystone.bochlab.dev/keyword: docs
    waystone.bochlab.dev/name: Paperless-ngx
    waystone.bochlab.dev/category: Home
spec:
  entryPoints: [websecure]
  routes:
    - kind: Rule
      match: 'Host(`docs.example.com`)'
      services: [{name: paperless, port: 80}]
  tls:
    secretName: waystone-tls
```

If all three APIs are installed and in use, set `resources: [ingresses, httproutes, ingressroutes]`. For a path-based app, add the full address under `metadata.annotations`, for example `waystone.bochlab.dev/url: https://apps.example.com/photos/`.

## Docker Compose

Use the [Compose installation](deployment.md#docker-compose) on a Linux Docker host with a group-readable socket at `/var/run/docker.sock`. The [discovery override](../deploy/examples/docker-discovery.yaml) runs a socket proxy on a private network. Only the proxy mounts the Docker socket. Keep that proxy private and treat it as privileged.

Run these commands in the directory with Waystone’s `compose.yaml`. Keep using both files on upgrades.

```sh
curl -fSLO https://raw.githubusercontent.com/Bochlab/waystone/v0.11.0/deploy/examples/docker-discovery.yaml
export DOCKER_GID="$(stat -c '%g' /var/run/docker.sock)"
docker compose -f compose.yaml -f docker-discovery.yaml up -d --wait
```

Add labels to the service **you want to open** and redeploy that service. It can belong to a different Compose project on the same Docker host.

```yaml
services:
  immich:
    # Keep the existing image, volumes and other settings.
    labels:
      waystone.keyword: photos
      waystone.name: Immich
      waystone.category: Media
      waystone.url: https://photos.example.com
```

The proxy allows `GET /containers/json` from Waystone. This endpoint can expose container metadata, including labels. Waystone asks Docker to return running containers with the `waystone.keyword` label. The proxy restricts the path, so the label filter alone is not an access control. Never expose the daemon over an unauthenticated TCP port.

### Traefik labels

If you already have a [Traefik router](https://doc.traefik.io/traefik/reference/routing-configuration/other-providers/docker/) like this one, append `waystone.keyword` to its existing service labels. The name is optional. Keep your router settings and service port.

```yaml
services:
  grafana:
    labels:
      traefik.enable: "true"
      traefik.http.routers.grafana.rule: 'Host(`grafana.example.com`)'
      traefik.http.routers.grafana.tls: "true"
      traefik.http.services.grafana.loadbalancer.server.port: "3000"
      waystone.keyword: metrics
      waystone.name: Grafana
```

For a [list of labels](https://docs.docker.com/reference/compose-file/services/#labels), append `- "waystone.keyword=metrics"` instead. Recreate the app container with `docker compose up -d grafana` or your usual deployment tool. Try `go metrics` after the next sync.

## Reuse existing metadata

Already using Homepage? Add only the keyword if the service has a working Homepage link. Waystone reads the following fields in order.

| Value | Kubernetes annotations | Docker labels |
| --- | --- | --- |
| Required keyword | `waystone.bochlab.dev/keyword` | `waystone.keyword` |
| Display name | `waystone.bochlab.dev/name` or `gethomepage.dev/name` | `waystone.name` or `homepage.name` |
| Category | `waystone.bochlab.dev/category` or `gethomepage.dev/group` | `waystone.category` or `homepage.group` |
| Address | `waystone.bochlab.dev/url` or `gethomepage.dev/href` | `waystone.url` or `homepage.href` |
| Icon | `waystone.bochlab.dev/icon` or `gethomepage.dev/icon` | `waystone.icon` or `homepage.icon` |

The icon can be a [bundled ID](api.md#icons) or a Homepage value such as `grafana.png` or `sh-octelium.svg` that matches the name of a bundled icon. Waystone downloads nothing. Other names, `mdi-` and `si-` symbols and image URLs use automatic matching.

Without an address, Waystone assumes HTTPS for a single host at the root path. It recognizes a simple Ingress, HTTPRoute or Traefik `Host("photos.example.com")` rule. A Docker service can use its existing `traefik.http.routers.immich.rule` label. Supply the full HTTP or HTTPS address for other ports, HTTP-only services, multiple hosts, wildcards or more complex rules. Discovered links are static. Waystone never visits the destination during discovery.

## Check the result

Open **Settings → Discovery** as an administrator. **Sync now** checks your services at once and shows the result. Waystone also does this by itself every minute. Return to **Shortcuts** and search for `docker` or `kubernetes`. Try `go photos` from the browser.

- **Skipped entries** shows signed-in administrators up to 20 container names or Kubernetes resource paths and reasons per source. Details come from the last complete sync since startup. They stay out of open access, metrics and the copyable diagnostics summary. Correct the service metadata and choose **Sync now**.
- A skip usually means a missing or invalid destination, an invalid keyword or a conflict. Shared keywords and aliases already in use are protected. Two services from the same source claiming one keyword are both skipped. Personal shortcuts still take priority.
- **Sync failed** keeps the previous complete results for that source. Check the Waystone logs, proxy availability, namespace permissions and installed route types. A failure in one selected namespace pauses all Kubernetes updates until the list succeeds.
- **Unavailable** means the service disappeared, lost its keyword or no longer has a valid unique entry. Its old keyword is free. An administrator can remove the unavailable row permanently. A configured `go` fallback still handles unmatched queries.

Change links in deployment metadata. Keeping the same namespace, route kind and resource name preserves favorites and counts. For Docker, keep the Compose project and service names or the standalone container name. Identical Compose replicas share a shortcut.

To turn discovery off, set `discovery.namespaces: []` and upgrade Helm, or recreate Waystone without the Docker override and remove the unused proxy. Existing entries for that source become unavailable. [Database backups](backup.md) retain their history. Directory exports omit them.
