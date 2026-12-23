#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
out="$PWD/.bin/bench"
mkdir -p "$out"
go build -o .bin/alela ./cmd/alela
docker build -q -t alela-local-lighthouse benchmarks/lighthouse
docker build -q -t alela-local-svelte benchmarks/ssr/svelte
for site in "${@:-sites}"; do
 root=examples/$site
 if [ "$site" = go ];then root=benchmarks/ssr/go;fi
 endpoint=/
 if [ "$site" = go ] || [ "$site" = bun ];then endpoint=/dyn;fi
 if [ "$site" = bun ]; then
 id=$(docker run --rm -d --cpus=1 --memory=512m alela-local-svelte)
 else
 CGO_ENABLED=0 GOOS=linux .bin/alela build -o "$out/$site-server" "$root"
 id=$(docker run --rm -d --cpus=1 --memory=512m -v "$out:/bench:ro" --entrypoint "/bench/$site-server" oven/bun:1.4.3-alpine -addr 0.0.0.0:8093)
 fi
 trap 'docker rm -f "$id" >/dev/null' EXIT
 docker run --rm --network "container:$id" alela-local-lighthouse --preset=desktop "http://127.0.0.1:8093$endpoint" > "$out/$site.json"
 docker rm -f "$id" >/dev/null
 trap - EXIT
done
