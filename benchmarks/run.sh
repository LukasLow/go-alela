#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
out="$PWD/.bin/bench"
mkdir -p "$out" benchmarks/results
go build -o .bin/alela ./cmd/alela
CGO_ENABLED=0 GOOS=linux .bin/alela build -o "$out/bench" benchmarks/ssr/go
CGO_ENABLED=0 GOOS=linux go build -o "$out/load" ./benchmarks/ssr/load
docker build -q -t alela-local-svelte benchmarks/ssr/svelte
docker build -q -t alela-local-lighthouse benchmarks/lighthouse
image=oven/bun:1.4.3-alpine
start() {
 docker run --rm -d --cpus=1 --memory=512m -v "$out:/bench:ro" "$@"
}
a=$(start --entrypoint /bench/bench "$image" -addr 0.0.0.0:8093)
trap 'docker rm -f "$a" ${b:+"$b"} >/dev/null' EXIT
b=$(start alela-local-svelte)
load(){
 docker run --rm --cpus=2 --network "container:$id" -v "$out:/bench:ro" --entrypoint /bench/load "$image" "http://127.0.0.1:8093/$endpoint" "$@"
}
log="$out/requests.log"
echo 'runtime,round,path,clients,bytes,seconds,requests,errors,rps,p50us,p95us,p99us' > "$log"
for round in 1 2 3; do
 order="go bun"; if [ "$round" = 2 ]; then order="bun go"; fi
 for runtime in $order; do
 id=$a; if [ "$runtime" = bun ];then id=$b;fi
 for endpoint in dyn ''; do
 load 8 1 >/dev/null
 for c in 1 32;do
 row=$(load "$c" 4)
 echo "$runtime,$round,/$endpoint,$row" | tee -a "$log"
 done
 done
 done
done
cp "$log" benchmarks/results/requests.log
for runtime in go bun;do
 id=$a; if [ "$runtime" = bun ];then id=$b;fi
 docker run --rm --network "container:$id" alela-local-lighthouse --preset=desktop http://127.0.0.1:8093/dyn > "$out/$runtime.json"
done
