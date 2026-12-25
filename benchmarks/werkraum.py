"""Exercise the compiled Werkraum example with disposable persistent storage."""
from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager, closing
import http.client
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
from urllib.parse import urlencode

ROOT = Path(__file__).resolve().parents[1]


@contextmanager
def serve(binary, data):
    env = dict(os.environ, WERKRAUM_DATA_DIR=str(data), ALELA_ADDR="127.0.0.1:0",
               ALELA_MANAGED_STDIN="1")
    with subprocess.Popen([binary], env=env, stdin=subprocess.PIPE, stderr=subprocess.PIPE,
                          text=True) as server:
        try:
            line = server.stderr.readline().strip()
            address = line.partition("http://")[2]
            if not address.startswith("127.0.0.1:"):
                raise RuntimeError(line)
            yield address
        finally:
            server.stdin.close()
            try:
                status = server.wait(timeout=10)
            except subprocess.TimeoutExpired:
                server.kill()
                raise
            if status:
                raise RuntimeError(server.stderr.read())


def page(client):
    client.request("GET", "/")
    response = client.getresponse()
    body = response.read()
    if response.status != 200 or not response.getheader("Content-Security-Policy") or not body:
        raise RuntimeError(f"invalid dashboard response {response.status}")
    return body


def move(client, task, version, status, expected=204):
    payload = urlencode(dict(action="move", id=task, version=version, status=status))
    client.request("POST", "/api/action", payload, {
        "Content-Type": "application/x-www-form-urlencoded", "Accept": "application/json"})
    response = client.getresponse()
    response.read()
    if response.status != expected:
        raise RuntimeError(f"move returned {response.status}, expected {expected}")


def run(directory):
    binary = directory / "werkraum.exe"
    subprocess.run(["go", "run", "./cmd/alela", "build", "-o", binary, "examples/werkraum"],
                   cwd=ROOT, check=True, stdout=subprocess.DEVNULL)
    data = directory / "data"
    board = data / "board.json"
    with serve(binary, data) as address:
        with closing(http.client.HTTPConnection(address, timeout=15)) as client:
            page(client)
        initial = json.loads(board.read_bytes())
        tasks = initial["Tasks"][:4]
        end = time.monotonic() + 30

        def worker(task):
            count = 0
            with closing(http.client.HTTPConnection(address, timeout=15)) as client:
                while time.monotonic() < end:
                    if task:
                        move(client, task["ID"], task["Version"] + count, ("open", "done")[count % 2])
                    else:
                        page(client)
                    count += 1
            return count

        with ThreadPoolExecutor(max_workers=8) as pool:
            counts = list(pool.map(worker, tasks + [None] * 4))
        if len(tasks) != 4 or min(counts) == 0:
            raise RuntimeError("incomplete workload")
    saved = json.loads(board.read_bytes())
    if saved["Revision"] != initial["Revision"] + sum(counts[:4]):
        raise RuntimeError("lost revision")
    current = {row["ID"]: row for row in saved["Tasks"]}
    for task, count in zip(tasks, counts):
        row = current[task["ID"]]
        if row["Version"] != task["Version"] + count or row["Status"] != ("open", "done")[(count-1) % 2]:
            raise RuntimeError("lost task update")
    with serve(binary, data) as address:
        with closing(http.client.HTTPConnection(address, timeout=15)) as client:
            page(client)
            move(client, tasks[0]["ID"], tasks[0]["Version"], "active", 409)
    if json.loads(board.read_bytes()) != saved:
        raise RuntimeError("rejected update changed persisted state")
    print(f"PASS 30s reads={sum(counts[4:])} writes={sum(counts[:4])} restart=ok stale=409")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as work:
        run(Path(work))
