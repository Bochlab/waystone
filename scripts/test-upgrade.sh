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
  app=$(docker create --network "$network" -v /data -p "127.0.0.1:$port:8080" \
    -e WAYSTONE_MCP=true -e WAYSTONE_DATABASE_URL="$dsn" "$image")
  if [[ $engine == sqlite && $name != seed ]]; then
    docker cp -a - "$app:/data" < "$work/data.tar"
  fi
  docker start "$app" >/dev/null
  # Reuse the original browser origin and paths for both independent copies.
  if [[ $name == seed ]]; then
    url="http://$(docker port "$app" 8080/tcp)"
    port=${url##*:}
  fi
  curl -fs --retry 10 --retry-delay 1 --retry-all-errors "$url/readyz" >/dev/null
  jar="$work/$engine-$name"
}

api() {
  local endpoint=$1
  shift
  curl -fsS -b "$jar" -c "$jar" "$url/api/$endpoint" "$@"
}

redirect() {
  local result
  result=$(curl -fsS -b "$jar" -o /dev/null -w '%{response_code} %header{cache-control} %header{location}' "$url/s/$1")
  [[ $result == "302 no-store https://$2.example.org/${3:-}" ]]
}

check_copy() {
  start "$1" "$2"
  api login --json "$owner"
  api session | jq -e '.user.owner and .user.admin and .mcp' >/dev/null
  api shortcuts | jq -e --arg id "$shared" --arg repo "$repo" 'length==2 and all(.[]; .personal|not)
    and any(.[]; .id==$id and .favorite and .uses==1)
    and any(.[]; .id==$repo and .icon=="generic-code" and .uses==1)' >/dev/null
  # Two visits went to go. The one to the personal link does not count.
  api providers | jq -e 'any(.[]; .key=="go" and .uses==1) and any(.[]; .key=="work" and .uses==1)' >/dev/null
  redirect 'go?q=pics' shared
  redirect "$command" git "$target"
  api login --json "$member"
  api session | jq -e '.user.admin == false' >/dev/null
  api shortcuts | jq -e --arg id "$personal" 'length==3 and any(.[]; .id==$id and .personal and .favorite and .uses==1)
    and all(.[]; .personal or (.favorite|not))' >/dev/null
  [[ $(curl -sS -b "$jar" -o /dev/null -w '%{response_code}' "$url/api/providers" --json '{"key":"other","name":"Other"}') == 403 ]]
  redirect 'go?q=pics' personal
  redirect 'go?q=photos' shared
  redirect "$command" git "$target"
  # Existing tokens retain the issuing account's write access across migrations.
  api "shortcuts/$shared/favorite" -H "Authorization: Bearer $token" -X PUT --json '{"favorite":false}'
  api shortcuts -H "Authorization: Bearer $token" | jq -e 'length==2 and all(.[]; .favorite|not)' >/dev/null
  docker stop "$app" >/dev/null
  docker rm -v "$app" >/dev/null
  app=
  echo "$engine $2 passed"
}

command='work?q=code+bochlab+caf%C3%A9%2F%231'
target='bochlab/caf%C3%A9%2F%231'
echo "Rehearsing from $tag to $candidate"
for engine in sqlite postgres; do
  port=
  start "$previous" seed
  api setup --json "$owner"
  api users --json "$member" >/dev/null
  shared=$(api shortcuts --json '{"keyword":"photos","aliases":["pics"],"name":"Shared","favorite":true,"url":"https://shared.example.org/"}' | jq -er .id)
  api providers --json '{"key":"work","name":"Work","enabled":true}' >/dev/null
  repo=$(api shortcuts --json '{"provider":"work","keyword":"repo","aliases":["code"],"icon":"generic-code","name":"Repository","url":"https://git.example.org/{1}/{2}"}' | jq -er .id)
  token=$(api tokens --json '{"name":"previous"}' | jq -er .token)
  redirect "$command" git "$target"
  redirect 'go?q=pics' shared
  api login --json "$member"
  personal=$(api shortcuts --json '{"keyword":"pics","name":"Personal","personal":true,"favorite":true,"url":"https://personal.example.org/"}' | jq -er .id)
  redirect 'go?q=pics' personal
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
