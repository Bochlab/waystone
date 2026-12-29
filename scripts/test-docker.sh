#!/usr/bin/env bash
set -euo pipefail

image=${1:-waystone:ci}
container=
work=$(mktemp -d)
helper=alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
volume=$(docker volume create)
restored=$(docker volume create)
small=$(docker volume create --opt type=tmpfs --opt device=tmpfs --opt o=size=2m,uid=65532,gid=65532)
cleanup() {
  local result=$?
  if [[ -n "$container" ]]; then
    if (( result )); then docker logs "$container" || true; fi
    docker rm -f "$container" >/dev/null || result=1
  fi
  docker volume rm "$volume" "$restored" "$small" >/dev/null || result=1
  rm -r "$work" || result=1
  exit "$result"
}
trap cleanup EXIT

start() {
  local data=$1
  container=$(docker create --read-only --cap-drop ALL --security-opt no-new-privileges \
    -v "$data:/data" -p 127.0.0.1::8080 -e WAYSTONE_SETUP_KEY=isolated-test "$image")
  docker start "$container" >/dev/null
  url="http://$(docker port "$container" 8080/tcp)"
  curl -fs --retry 10 --retry-delay 1 --retry-all-errors "$url/readyz" >/dev/null
  docker exec "$container" /waystone healthcheck
}

[[ "$(docker image inspect --format '{{.Config.User}}' "$image")" == 65532:65532 ]]
start "$volume"
[[ "$(curl -fsS "$url/")" == *Waystone* ]]
curl -fsS "$url/licenses.txt" | grep "^Go runtime and standard library " >/dev/null
curl -fsS "$url/api/setup" --json '{"open":true,"setupKey":"isolated-test"}' >/dev/null
curl -fsS "$url/api/shortcuts" --json '{"provider":"go","keyword":"nas","name":"NAS","url":"https://nas.example.com/"}' >/dev/null
docker exec "$container" /waystone backup /data/backup.db
docker cp "$container:/data/backup.db" - | tar -tvf - | grep '^-rw------- .*65532/65532' >/dev/null
if docker exec "$container" /waystone backup /data/backup.db 2>/dev/null; then exit 1; fi
# Mirror the private, per-attempt destination in docs/backup.md.
backup_copy() {
  dir=$(mktemp -d "$work/waystone-backup.XXXXXXXX") &&
    (umask 077 && docker exec "$container" /waystone backup - > "$dir/backup.partial") &&
    mv "$dir/backup.partial" "$dir/waystone-backup.db"
}
backup_copy
saved=$dir/waystone-backup.db
[[ $(stat -c %a "$dir") == 700 && $(stat -c %a "$saved") == 600 ]]
docker cp "$container:/data/backup.db" - | tar -xOf - | cmp - "$saved"
checksum=$(sha256sum "$saved")
# A terminal turns line endings into something else, so the command refuses to write to one.
if docker exec -t "$container" /waystone backup - > "$work/terminal.txt"; then exit 1; fi
grep -F 'waystone backup FILE' "$work/terminal.txt" >/dev/null
docker run --rm --network none -i -v "$restored:/data" "$helper" \
  sh -c 'cat > /data/waystone.db && chmod 600 /data/waystone.db && chown -R 65532:65532 /data' < "$saved"
for data in "$volume" "$restored"; do
  docker stop "$container" >/dev/null
  docker rm "$container" >/dev/null
  container=
  start "$data"
  [[ "$(curl -fsS -o /dev/null -w '%{redirect_url}' "$url/s/go?q=nas")" == https://nas.example.com/ ]]
done

# A full disk ends with an error and leaves no temporary copy behind.
docker rm -f "$container" >/dev/null
container=
start "$small"
on_small() { docker run --rm --network none -v "$small:/data" "$helper" sh -c "$1"; }
on_small 'cat /dev/zero > /data/full 2>/dev/null || true'
if backup_copy 2>/dev/null; then exit 1; fi
[[ ! -e "$dir/waystone-backup.db" && $(sha256sum "$saved") == "$checksum" ]]
[[ "$(on_small 'rm /data/full; ls /data')" != *partial* ]]
