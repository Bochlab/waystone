#!/usr/bin/env bash
set -euo pipefail

image=${1:-waystone:ci}
container=
volume=$(docker volume create)
cleanup() {
  if [[ -n "$container" ]]; then
    docker logs "$container"
    docker rm -f "$container" >/dev/null
  fi
  docker volume rm "$volume" >/dev/null
}
trap cleanup EXIT

start() {
  container=$(docker run -d --read-only --cap-drop ALL --security-opt no-new-privileges \
    -v "$volume:/data" -p 127.0.0.1::8080 -e WAYSTONE_SETUP_KEY=isolated-test "$image")
  url="http://$(docker port "$container" 8080/tcp)"
  curl -fs --retry 10 --retry-delay 1 --retry-all-errors "$url/readyz" >/dev/null
  docker exec "$container" /waystone healthcheck
}

[[ "$(docker image inspect --format '{{.Config.User}}' "$image")" == 65532:65532 ]]
start
[[ "$(curl -fsS "$url/")" == *Waystone* ]]
curl -fsS "$url/licenses.txt" | grep "^Go runtime and standard library " >/dev/null
curl -fsS "$url/api/setup" --json '{"open":true,"setupKey":"isolated-test"}' >/dev/null
curl -fsS "$url/api/shortcuts" --json '{"provider":"go","keyword":"nas","name":"NAS","url":"https://nas.example.com/"}' >/dev/null
docker stop "$container" >/dev/null
docker rm "$container" >/dev/null
container=
start
[[ "$(curl -fsS -o /dev/null -w '%{redirect_url}' "$url/s/go?q=nas")" == https://nas.example.com/ ]]
