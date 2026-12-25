"""Loopback transport controls. Run from the repository root."""
import csv
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

HERE = Path(__file__).resolve().parent
BENCH = HERE.parent
BUN = "oven/bun:1.4.3-alpine"
RUST = "rust:1-slim-bookworm"
TARGET = "http://127.0.0.1:8093/static/theme.css"
FIELDS = "runtime round clients bytes seconds requests errors rps p50us p95us p99us".split()


def run(*cmd, **kw):
    return subprocess.check_output(cmd, text=True, **kw).strip()


def measure(d, servers):
    css = (BENCH / "ssr/go/static/theme.css").read_bytes()
    assert len(css) > 4096
    (d / "theme.css").write_bytes(css)
    (d / "request.bin").write_bytes(
        b"GET /static/theme.css HTTP/1.1\r\nHost: 127.0.0.1:8093\r\nUser-Agent: Go-http-client/1.1\r\n\r\n")
    (d / "response.bin").write_bytes(
        b"HTTP/1.1 200 OK\r\nContent-Type: text/css; charset=utf-8\r\nContent-Length: "
        + str(len(css)).encode() + b"\r\n\r\n" + css)
    for name in ("control.js", "replay.rs"):
        shutil.copyfile(HERE / name, d / name)
    env = dict(os.environ, GOOS="linux", CGO_ENABLED="0")
    for path, binary in (("./benchmarks/ssr/load", "load"), ("./benchmarks/transport", "go")):
        run("go", "build", "-o", d / binary, path, env=env)
    docker = ["docker", "run", "--rm", "--pull=never"]
    print(run("go", "version"), run(*docker, "--network=none", RUST, "rustc", "-V"), flush=True)
    run(*docker, "--network=none", "-v", f"{d}:/bench", "-w", "/bench", RUST,
        "rustc", "--edition=2021", "-O", "-Dwarnings", "replay.rs", "-o", "rust")
    mount = f"{d}:/bench:ro"
    for key, image, cmd in [
        ("http", BUN, ["/bench/go"]), ("bun", BUN, ["bun", "/bench/control.js"]),
        ("split", BUN, ["/bench/go", "split"]), ("go", BUN, ["/bench/go", "replay"]),
        ("rust", RUST, ["/bench/rust"])]:
        servers[key] = run(*docker, "--network=none", "--cpus=1", "--memory=512m",
                           "-v", mount, "-d", "--entrypoint", cmd[0], image, *cmd[1:])

    def client(key, program, *args):
        return run(*docker, "--network", "container:" + servers[key], "--cpus=2",
                   "-v", mount, "--entrypoint", "/bench/" + program, BUN, *args)

    for key in servers:
        if key in ("http", "bun"):
            sample = json.loads(client(key, "load", TARGET, "probe", "0"))
            if sample["body"].encode() != css or sample["headers"]["Content-Type"][0] != "text/css; charset=utf-8":
                raise ValueError(key)
        else:
            client(key, "go", "check")
        print("verified", key, flush=True)
    with (BENCH.parent / ".bin/transport.csv").open("w") as stream:
        writer = csv.writer(stream, lineterminator="\n")
        writer.writerow(FIELDS)
        keys = list(servers)
        for turn in range(len(keys)):
            for clients in ("1", "32"):
                for key in keys[turn:] + keys[:turn]:
                    for duration in ("1", "2"):
                        row = client(key, "load", TARGET, clients, duration).split(",")
                        if int(row[1]) != len(css) or int(row[4]):
                            raise ValueError(row)
                    writer.writerow([key, turn + 1, *row])
                    stream.flush()
                    print(turn + 1, clients, key, row[5], flush=True)


if __name__ == "__main__":
    (BENCH.parent / ".bin").mkdir(exist_ok=True)
    servers = {}
    with tempfile.TemporaryDirectory(dir=BENCH.parent / ".bin") as tmp:
        try:
            measure(Path(tmp), servers)
        finally:
            for server in servers.values():
                subprocess.run(["docker", "rm", "-f", server], stdout=subprocess.DEVNULL)
