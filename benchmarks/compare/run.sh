#!/bin/sh
# Build the baseline from the committed source without changing the checkout.
set -eu
cd "$(dirname "$0")/../.."
out="$PWD/.bin/compare"
mkdir -p "$out"
base=$(mktemp -d)
ids=""
cleanup(){
 for id in $ids; do docker rm -f "$id" >/dev/null || true; done
 rm -rf "$base"
}
trap cleanup EXIT
ref=${1:-a2fe9c0}
git archive "$ref" > "$base/source.tar"
tar -xf "$base/source.tar" -C "$base"
compile(){
 go build -o "$out/$1-cli" ./cmd/alela
 CGO_ENABLED=0 GOOS=linux "$out/$1-cli" build -o "$out/$1" benchmarks/ssr/go
 "$out/$1-cli" generate -o "$base/$1-gen" benchmarks/ssr/go
 cp "$out/handler.go.txt" "$base/$1-gen/handler_test.go"
 (cd "$base/$1-gen" && go test -bench=. -benchmem -count=3 -benchtime=500ms) > "$out/$1-micro.log"
}
cp benchmarks/compare/handler.go.txt "$out/"
(cd "$base" && compile baseline)
compile candidate
CGO_ENABLED=0 GOOS=linux go build -o "$out/load" ./benchmarks/ssr/load
docker build -q -t alela-local-svelte benchmarks/ssr/svelte
image=oven/bun:1.4.3-alpine
start(){
 docker run --rm -d --cpus=1 --memory=512m -v "$out:/bench:ro" "$@"
}
for server in baseline candidate bun; do
 if [ "$server" = bun ];then id=$(start alela-local-svelte)
 else id=$(start --entrypoint "/bench/$server" "$image" -addr 0.0.0.0:8093)
 fi
 ids="$ids $id"; echo "$id" > "$out/$server.id"
done
load(){
 docker run --rm --cpus=2 --network "container:$id" -v "$out:/bench:ro" --entrypoint /bench/load "$image" "http://127.0.0.1:8093/$endpoint" "$@"
}
echo 'runtime,round,path,clients,bytes,seconds,requests,errors,rps,p50us,p95us,p99us' > "$out/requests.log"
for round in 1 2 3; do
 case "$round" in
  1) order="baseline candidate bun";;
  2) order="candidate bun baseline";;
  3) order="bun baseline candidate";;
 esac
 for runtime in $order; do
  id=$(cat "$out/$runtime.id")
  for endpoint in dyn '';do
   load 8 1 >/dev/null
   row=$(load 32 4)
   echo "$runtime,$round,/$endpoint,$row" | tee -a "$out/requests.log"
  done
 done
done
cp "$out/"*.log benchmarks/compare/
python3 benchmarks/compare/report.py
