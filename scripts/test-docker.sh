#!/usr/bin/env bash
set -euo pipefail

image=${1:-waystone:ci}
container=
volume=$(docker volume create)
cleanup() {
  local result=$?
  if [[ -n "$container" ]]; then
    if (( result )); then docker logs "$container" || true; fi
    docker rm -f "$container" >/dev/null || result=1
  fi
  docker volume rm "$volume" >/dev/null || result=1
  exit "$result"
}
trap cleanup EXIT

start() {
  container=$(docker create --read-only --cap-drop ALL --security-opt no-new-privileges \
    -v "$volume:/data" -p 127.0.0.1::8080 -e WAYSTONE_SETUP_KEY=isolated-test "$image")
  docker start "$container" >/dev/null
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
