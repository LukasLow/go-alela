"""Run paired HTTP cases in disposable Docker containers. No published ports."""
import argparse
import csv
import json
import os
from pathlib import Path
import re
import shutil
import statistics
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
HERE = ROOT / "benchmarks"
IMAGE = "oven/bun:1.4.3-alpine"
FIELDS = "runtime round case clients bytes seconds requests errors rps p50us p95us p99us".split()


def run(*cmd, **kwargs):
    return subprocess.check_output(cmd, cwd=ROOT, text=True, **kwargs).strip()


def validate(case, sample):
    h = {k.lower(): v[0] for k, v in sample["headers"].items()}
    if h.get("content-type", "").split(";")[0] != case["type"] or h.get("cache-control", "") != case["cache"]:
        raise ValueError(f"wrong response headers {h}")
    body = sample["body"]
    if case["type"] == "text/html":
        clean = re.sub(r"<!--.*?-->", "", body, flags=re.S)
        rows = re.findall(r"<article>\s*<h2>(.*?)</h2>\s*<p>(.*?)</p>\s*</article>", clean)
        if rows != [(f"Product {i}", f"{i % 9 + 1}.00 €") for i in range(100)]:
            raise ValueError("unexpected product list")
    elif body.encode() != (HERE / "ssr/go/static/theme.css").read_bytes():
        raise ValueError("asset mismatch")
    csp = h["content-security-policy"]
    nonces = re.findall(r"'nonce-([^']+)'", csp)
    if len(nonces) != 2 or nonces[0] != nonces[1]:
        raise ValueError("expected matching script and style nonces")
    keys = "x-content-type-options x-frame-options referrer-policy cross-origin-opener-policy cross-origin-resource-policy permissions-policy".split()
    return [csp.replace(nonces[0], "NONCE"), *(h[k] for k in keys)], nonces[0]


def measure(args, out, ids):
    env = dict(os.environ, CGO_ENABLED="0", GOOS="linux")
    run("go", "build", "-o", out / "cli", "./cmd/alela")
    run(out / "cli", "build", "-o", out / "server", "benchmarks/ssr/go", env=env)
    run("go", "build", "-o", out / "load", "./benchmarks/ssr/load", env=env)
    shutil.copyfile(HERE / "ssr/go/static/theme.css", out / "theme.css")
    bun = run("docker", "build", "-q", "benchmarks/ssr/svelte").splitlines()[-1]
    mount = f"{out}:/bench:ro"
    server = ["docker", "run", "--rm", "-d", "--cpus=1", "--memory=512m", "-v", mount]
    if args.baseline:
        shutil.copyfile(args.baseline, out / "baseline")
        (out / "baseline").chmod(0o755)
        ids["base"] = run(*server, "--entrypoint", "/bench/baseline", IMAGE, "-addr", "0.0.0.0:8093")
    ids["go"] = run(*server, "--entrypoint", "/bench/server", IMAGE, "-addr", "0.0.0.0:8093")
    ids["bun"] = run(*server, "-e", "PAIRED=1", bun)

    def load(runtime, case, clients, seconds):
        return run("docker", "run", "--rm", "--cpus=2", "--network", "container:" + ids[runtime],
                   "-v", mount, "--entrypoint", "/bench/load", IMAGE,
                   "http://127.0.0.1:8093" + case["path"], str(clients), str(seconds))

    cases = {p.parent.name: json.loads(p.read_text()) for p in sorted(HERE.glob("testdata/*/case.json"))
             if not args.case or p.parent.name == args.case}
    if not cases:
        raise ValueError("no matching cases")
    for name, case in cases.items():
        policies = []
        for runtime in ids:
            first, second = [validate(case, json.loads(load(runtime, case, "probe", 0))) for _ in range(2)]
            if first[1] == second[1] or first[0] != second[0]:
                raise ValueError(f"{name} {runtime} reused a nonce or changed policy")
            policies.append(first[0])
        if any(policy != policies[0] for policy in policies[1:]):
            raise ValueError(f"{name} security policy mismatch: {policies}")
        print("verified", name, flush=True)
    if args.check:
        return
    rows = []
    with args.output.open("w") as stream:
        writer = csv.writer(stream, lineterminator="\n")
        writer.writerow(FIELDS)
        for turn in range(args.rounds):
            order = list(ids)
            offset = turn % len(order)
            order = order[offset:] + order[:offset]
            for name, case in cases.items():
                for clients in args.clients:
                    for runtime in order:
                        load(runtime, case, clients, 1)
                        row = [runtime, turn + 1, name, *load(runtime, case, clients, args.seconds).split(",")]
                        writer.writerow(row)
                        stream.flush()
                        rows.append(dict(zip(FIELDS, row, strict=True)))
                        print(*row, flush=True)
    for name in cases:
        for clients in args.clients:
            for runtime in ids:
                selected = [r for r in rows if r["case"] == name and r["runtime"] == runtime and int(r["clients"]) == clients]
                print(name, clients, runtime, "median rps / p95us", *(statistics.median(float(r[k]) for r in selected) for k in ("rps", "p95us")))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--baseline", type=Path, help="trusted Linux Alela server binary for the same fixture")
    parser.add_argument("--case")
    parser.add_argument("--check", action="store_true")
    parser.add_argument("--clients", type=int, nargs="+", default=[1, 32])
    parser.add_argument("--rounds", type=int, default=4)
    parser.add_argument("--seconds", type=int, default=4)
    parser.add_argument("--output", type=Path, default=ROOT / ".bin/paired.csv")
    args = parser.parse_args()
    if args.rounds < 1 or not 1 <= args.seconds <= 30 or any(not 1 <= n <= 128 for n in args.clients):
        parser.error("use positive rounds, 1–30 seconds and 1–128 clients")
    (ROOT / ".bin").mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(dir=ROOT / ".bin") as work:
        ids = {}
        try:
            measure(args, Path(work), ids)
        finally:
            for container in ids.values():
                subprocess.run(["docker", "rm", "-f", container], stdout=subprocess.DEVNULL)


if __name__ == "__main__":
    main()
