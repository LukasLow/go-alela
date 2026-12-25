"""Four CPU comparison. Run from the repository root with Docker."""
import argparse
import csv
from concurrent.futures import ThreadPoolExecutor, TimeoutError
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import time

from paired import HERE, IMAGE, ROOT, run, validate

CASES = {p.parent.name: json.loads(p.read_text()) for p in (HERE / "testdata").glob("*/case.json")}
FIELDS = ("runtime round case clients seconds requests errors rps p50us p95us p99us "
          "client_cores server_cores anon_mib peak_mib oom_kills").split()
PROFILES = [("paced", 512, 8), ("static", 128, 4), ("cached", 128, 4),
            ("ssr", 128, 4), ("mixed", 128, 4), ("mixed", 512, 5)]


def stats(container):
    values = run("docker", "exec", container, "sh", "-ec",
                 """cd /sys/fs/cgroup
                 awk '/^usage_usec / {print $2}' cpu.stat
                 awk '/^anon / {print $2}' memory.stat
                 cat memory.peak
                 awk '/^oom_kill / {print $2}' memory.events""")
    return time.monotonic(), *map(int, values.split())


def measure(out, ids, soak, workers):
    env = dict(os.environ, CGO_ENABLED="0", GOOS="linux")
    run("go", "build", "-o", out / "cli", "./cmd/alela")
    run(out / "cli", "build", "-o", out / "server", "benchmarks/ssr/go", env=env)
    for binary, path in (("probe", "ssr/load"), ("driver", "multicore")):
        run("go", "build", "-o", out / binary, "./benchmarks/" + path, env=env)
    shutil.copyfile(HERE / "ssr/go/static/theme.css", out / "theme.css")
    bun = run("docker", "build", "-q", "benchmarks/ssr/svelte").splitlines()[-1]
    mount = f"{out}:/bench:ro"
    server = ["docker", "run", "--rm", "-d", "--network=none", "--cpus=4",
              "--cpuset-cpus=0-3", "--memory=512m", "--memory-swap=512m", "-v", mount]
    go = "go4" if workers else "go"
    if workers:
        ids[go] = run(*server, "-e", "GOMAXPROCS=1", "--entrypoint", "sh", IMAGE, "-ec",
                      'for port in 8093 8094 8095 8096; do /bench/server -addr 127.0.0.1:$port & done; wait')
    else:
        ids[go] = run(*server, "-e", "GOMAXPROCS=4", "--entrypoint", "/bench/server",
                      IMAGE, "-addr", "127.0.0.1:8093")
    ids["bun"] = run(*server, "-e", "PAIRED=1", "--entrypoint", "sh", bun, "-ec",
                     'for port in 8093 8094 8095 8096; do PORT=$port bun dist/server.js & done; wait')

    def client(key, program, *args):
        return run("docker", "run", "--rm", "--cpus=4", "--cpuset-cpus=4-7",
                   "--network", "container:" + ids[key], "-v", mount,
                   "--entrypoint", "/bench/" + program, IMAGE, *map(str, args))

    ports = {go: 4 if workers else 1, "bun": 4}
    for name, case in CASES.items():
        policies = []
        nonces = set()
        for key in ids:
            for port in range(8093, 8093 + ports[key]):
                url = f"http://127.0.0.1:{port}" + case["path"]
                for _ in range(2):
                    policy, nonce = validate(case, json.loads(client(key, "probe", url, "probe", 0)))
                    if nonce in nonces or (policies and policies[0] != policy):
                        raise ValueError(f"{name} response policy mismatch or reused nonce")
                    policies.append(policy)
                    nonces.add(nonce)
        print("verified", name, flush=True)

    output = "soak" if soak else ("workers" if workers else "multicore")
    profiles = [("mixed", 512, 60)] if soak else PROFILES
    with (ROOT / ".bin" / (output + ".csv")).open("w") as stream:
        writer = csv.writer(stream, lineterminator="\n")
        writer.writerow(FIELDS)
        for turn in range(1 if soak else 4):
            for name, count, seconds in profiles:
                for key in (list(ids) if turn % 2 == 0 else list(reversed(ids))):
                    args = [key, "driver", ports[key], name, count]
                    warmup = client(*args, 2 if name == "paced" else 1).split(",")
                    if int(warmup[2]):
                        raise ValueError(warmup)
                    begin, cpu, *_ = stats(ids[key])
                    if soak:
                        path = ROOT / ".bin" / f"soak-{key}.csv"
                        with path.open("w") as trace, ThreadPoolExecutor(1) as pool:
                            series = csv.writer(trace, lineterminator="\n")
                            series.writerow(["seconds", "anon_mib", "peak_mib", "oom_kills"])
                            future = pool.submit(client, *args, seconds)
                            while True:
                                try:
                                    sample = future.result(timeout=5).split(",")
                                    break
                                except TimeoutError:
                                    tick, _, anon, peak, kills = stats(ids[key])
                                    series.writerow([round(tick - begin, 2), round(anon / 2**20, 1),
                                                     round(peak / 2**20, 1), kills])
                                    trace.flush()
                    else:
                        sample = client(*args, seconds).split(",")
                    end, used, anon, peak, kills = stats(ids[key])
                    row = [key, turn + 1, name, count, *sample,
                           round((used - cpu) / 1e6 / (end - begin), 2),
                           round(anon / 2**20, 1), round(peak / 2**20, 1), kills]
                    writer.writerow(row)
                    stream.flush()
                    print(*row, flush=True)
                    if kills or int(sample[2]):
                        raise RuntimeError("request failure or OOM")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--soak", action="store_true")
    mode.add_argument("--workers", action="store_true")
    args = parser.parse_args()
    ids = {}
    (ROOT / ".bin").mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(dir=ROOT / ".bin") as tmp:
        try:
            measure(Path(tmp), ids, args.soak, args.workers)
        finally:
            for container in ids.values():
                subprocess.run(["docker", "rm", "-f", container], stdout=subprocess.DEVNULL)
