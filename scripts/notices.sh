#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export LC_ALL=C CGO_ENABLED=0

# The embedded notices cover all release targets, including platform-specific imports.
{
  cat LICENSE
  printf '\n'
  cat web/public/licenses.txt
  root=$(go env GOROOT)
  printf '\n\nGo runtime and standard library (%s)\n' "$(go env GOVERSION)"
  cat "$root/LICENSE" "$root/PATENTS"

  for os in linux darwin windows; do
    for arch in amd64 arm64; do
      GOOS=$os GOARCH=$arch go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' .
    done
  done | sort -u | while read -r module version dir; do
    if [[ ! -s "$dir/LICENSE" ]]; then
      echo "Review missing license for $module $version" >&2
      exit 1
    fi
    for file in "$dir"/LICENSE* "$dir"/NOTICE "$dir"/PATENTS "$dir"/*/LICENSE; do
      [[ -f "$file" && "$file" != */LICENSE-LOGO ]] || continue
      printf '\n\n%s %s (%s)\n' "$module" "$version" "${file#"$dir"/}"
      cat "$file"
    done
  done
} > web/dist/licenses.txt
