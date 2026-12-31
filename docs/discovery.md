# Automatic discovery

Add a label to a Docker container or a Kubernetes route, and Waystone creates the shortcut for you. When the address changes, the shortcut follows within a minute.

Discovery is off until you turn it on, and Waystone only adds services that you label.

**Everyone can see these shortcuts.** Anyone who can edit your labels can add one, so keep passwords and private addresses out of them.

## Docker Compose

This works on a Linux host with the [Compose install](deployment.md#docker-compose). It adds a small proxy, because access to the Docker socket would otherwise give Waystone full control of Docker.

1. In the folder with Waystone’s `compose.yaml`, run this once.

   ```sh
   curl -fSLO https://raw.githubusercontent.com/Bochlab/waystone/v0.14.1/deploy/examples/docker-discovery.yaml
   echo "COMPOSE_FILE=compose.yaml:docker-discovery.yaml" >> .env
   echo "DOCKER_GID=$(stat -c '%g' /var/run/docker.sock)" >> .env
   docker compose up -d --wait
   ```

   If `.env` already has a `COMPOSE_FILE` line, add `:docker-discovery.yaml` to that line instead.

2. Add labels to the service you want to open and restart it with `docker compose up -d`. It can be in any Compose project on this host.

   ```yaml
   services:
     immich:
       # Keep your other settings.
       labels:
         waystone.keyword: photos
         waystone.name: Immich
         waystone.category: Media
         waystone.url: https://photos.example.com
   ```

Now `go photos` opens Immich.

## Kubernetes

1. Add the namespaces and route types to your `values.yaml` and run your [Helm upgrade](kubernetes.md#upgrade). Waystone may then list these routes and nothing else. The namespaces must already exist.

   ```yaml
   discovery:
     namespaces: [media, tools]
     resources: [ingresses, httproutes]
   ```

2. Annotate a route.

   ```sh
   kubectl annotate -n media ingress immich \
     waystone.bochlab.dev/keyword=photos \
     waystone.bochlab.dev/name=Immich \
     waystone.bochlab.dev/category=Media
   ```

Waystone takes the address from the route. If you use GitOps, put the annotations in the route’s file, or your tool may remove them again.

`resources` accepts `ingresses`, `httproutes` for the Gateway API and `ingressroutes` for Traefik. List only types that your cluster has.

## Check the result

Open **Settings → Discovery**. **Sync now** checks your services at once.

![Discovery settings with Sync now, three Docker shortcuts and one skipped entry with its reason](assets/discovery.webp)

- **Skipped** entries show the reason. Usually the address is missing or the keyword is taken.
- **Sync failed** keeps your working shortcuts. Look at the Waystone log.
- **Unavailable** in the shortcut list means that the service or its label is gone. An administrator can delete the entry.

To change a discovered shortcut, change its labels. Favorites and visit counts stay as long as the service keeps its name.

## Labels and annotations

| Value | Docker label | Kubernetes annotation |
| --- | --- | --- |
| Keyword, required | `waystone.keyword` | `waystone.bochlab.dev/keyword` |
| Name | `waystone.name` | `waystone.bochlab.dev/name` |
| Category | `waystone.category` | `waystone.bochlab.dev/category` |
| Address | `waystone.url` | `waystone.bochlab.dev/url` |
| Icon | `waystone.icon` | `waystone.bochlab.dev/icon` |

Categories are optional. A list where no shortcut has one shows no category column and no filter. An empty category also ignores the Homepage group.

You can leave out the address if the service has a Homepage link, a simple Traefik `Host(…)` rule or a route with a single host name. Waystone then uses that host with `https://`. Set the address yourself for plain HTTP, another port, a path or several host names.

The icon is an [icon ID](https://waystone.bochlab.dev/api/list-icons/). Without one, Waystone picks an icon by name.

### Homepage

If you already label services for [Homepage](https://gethomepage.dev/), add only the keyword. Waystone also reads `homepage.name`, `homepage.group`, `homepage.href` and `homepage.icon`, and the same annotations under `gethomepage.dev/`.

### Traefik labels

A container with a Traefik router needs only the keyword.

```yaml
services:
  grafana:
    labels:
      traefik.enable: "true"
      traefik.http.routers.grafana.rule: 'Host(`grafana.example.com`)'
      waystone.keyword: metrics
      waystone.name: Grafana
```

### Cilium and Traefik routes

With Cilium or another Gateway API controller, annotate the HTTPRoute.

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: immich
  namespace: media
  annotations:
    waystone.bochlab.dev/keyword: photos
    waystone.bochlab.dev/name: Immich
spec:
  parentRefs: [{name: media, sectionName: https}]
  hostnames: [photos.example.com]
  rules:
    - backendRefs: [{name: immich, port: 80}]
```

A Traefik IngressRoute takes the same annotations. Add `ingressroutes` to `discovery.resources`.

## Turn it off

With Docker, remove `docker-discovery.yaml` from the `COMPOSE_FILE` line in `.env` and run `docker compose up -d --remove-orphans`. With Kubernetes, set `discovery.namespaces: []` and run your Helm upgrade. The shortcuts become unavailable and you can delete them.
