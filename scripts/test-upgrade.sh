#!/usr/bin/env bash
set -euo pipefail

candidate=${1:-waystone:ci}
tag=$(gh api repos/Bochlab/waystone/releases/latest --jq .tag_name)
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]
previous=ghcr.io/bochlab/waystone:${tag#v}
work=$(mktemp -d)
app='' db='' network=''
cleanup() {
  local result=$?
  if [[ -n $app ]]; then docker rm -fv "$app" >/dev/null || result=1; fi
  if [[ -n $db ]]; then docker rm -fv "$db" >/dev/null || result=1; fi
  if [[ -n $network ]]; then docker network rm "$network" >/dev/null || result=1; fi
  rm -r "$work" || result=1
  exit "$result"
}
trap cleanup EXIT
network=$(docker network create "waystone-upgrade-$$")
export POSTGRES_PASSWORD
POSTGRES_PASSWORD=$(openssl rand -hex 24)
db=$(docker create --network "$network" --network-alias db -e POSTGRES_PASSWORD \
  postgres:19.0@sha256:f8f9045d6c44914ba11f543c384de341695e210d2af440c6b82a409de20a80c6)
docker start "$db" >/dev/null
owner=$(jq -nc --arg pw "$(openssl rand -hex 16)" '{username:"owner",password:$pw}')
member=$(jq -nc --arg pw "$(openssl rand -hex 16)" '{username:"member",password:$pw}')

start() {
  local image=$1 name=$2 dsn=
  if [[ $engine == postgres ]]; then
    if [[ $name == seed ]]; then
      for _ in {1..30}; do
        if docker exec "$db" pg_isready -h 127.0.0.1 -U postgres >/dev/null; then break; fi
        sleep 1
      done
    fi
    docker exec "$db" createdb -U postgres "$name"
    if [[ $name != seed ]]; then
      docker exec -i "$db" pg_restore -U postgres --exit-on-error -d "$name" < "$work/db.dump"
    fi
    dsn="postgresql://postgres:$POSTGRES_PASSWORD@db/$name?sslmode=disable"
  fi
  app=$(docker create --network "$network" -v /data -p 127.0.0.1::8080 -e WAYSTONE_DATABASE_URL="$dsn" "$image")
  if [[ $engine == sqlite && $name != seed ]]; then
    docker cp -a - "$app:/data" < "$work/data.tar"
  fi
  docker start "$app" >/dev/null
  url="http://$(docker port "$app" 8080/tcp)"
  curl -fs --retry 10 --retry-delay 1 --retry-all-errors "$url/readyz" >/dev/null
  jar="$work/$engine-$name"
}

api() {
  local endpoint=$1
  shift
  curl -fsS -b "$jar" -c "$jar" "$url/api/$endpoint" "$@"
}

redirect() {
  [[ $(curl -fsS -b "$jar" -o /dev/null -w '%{response_code} %{redirect_url}' "$url/s/go?q=$1") == "302 https://$2.example.org/" ]]
}

check_copy() {
  start "$1" "$2"
  api login --json "$owner"
  api session | jq -e '.user.owner and .user.admin' >/dev/null
  api shortcuts | jq -e --arg id "$shared" 'length==1 and .[0].id==$id and .[0].favorite and .[0].uses==1' >/dev/null
  api providers | jq -e '.[0].uses==2' >/dev/null
  redirect pics shared
  api login --json "$member"
  api session | jq -e '.user.admin == false' >/dev/null
  api shortcuts | jq -e --arg id "$personal" 'length==2 and any(.[]; .id==$id and .personal and .favorite and .uses==1)
    and any(.[]; (.personal or .favorite) | not)' >/dev/null
  redirect pics personal
  redirect photos shared
  docker stop "$app" >/dev/null
  docker rm -v "$app" >/dev/null
  app=
  echo "$engine $2 passed"
}

echo "Rehearsing from $tag"
for engine in sqlite postgres; do
  start "$previous" seed
  api setup --json "$owner"
  api users --json "$member" >/dev/null
  shared=$(api shortcuts --json '{"keyword":"photos","aliases":["pics"],"name":"Shared","favorite":true,"url":"https://shared.example.org/"}' | jq -er .id)
  redirect pics shared
  api login --json "$member"
  personal=$(api shortcuts --json '{"keyword":"pics","name":"Personal","personal":true,"favorite":true,"url":"https://personal.example.org/"}' | jq -er .id)
  redirect pics personal
  docker stop "$app" >/dev/null
  if [[ $engine == sqlite ]]; then
    docker cp "$app:/data/." - > "$work/data.tar"
  else
    docker exec "$db" pg_dump -U postgres -Fc seed > "$work/db.dump"
  fi
  docker rm -v "$app" >/dev/null
  app=
  check_copy "$candidate" upgrade
  check_copy "$previous" rollback
done
