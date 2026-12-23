"""Build an experimental server with a temporary Go HTTP/1 write buffer override.

This never edits GOROOT, the default build or the load generator. Use only as a
diagnostic against the stock server built from the same Alela revision.
"""
import json
import os
from pathlib import Path
import subprocess
import tempfile


ROOT = Path(__file__).resolve().parents[1]


def main():
    root = Path(subprocess.check_output(["go", "env", "GOROOT"], text=True).strip())
    source = root / "src/net/http/server.go"
    original = source.read_text()
    line = "c.bufw = newBufioWriterSize(checkConnErrorWriter{c}, 4<<10)"
    if original.count(line) != 1:
        raise SystemExit("unknown Go HTTP implementation, inspect before using this probe")
    out = ROOT / ".bin" / "transport-probe"
    out.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=out) as tmp:
        work = Path(tmp)
        candidate = work / "server.go"
        candidate.write_text(original.replace(line, line.replace("4<<10", "8<<10")))
        overlay = work / "overlay.json"
        overlay.write_text(json.dumps({"Replace": {str(source): str(candidate)}}))
        flag = f"-overlay={overlay}"
        subprocess.run(["go", "test", flag, "-count=1", "-v", "-run", "^TestHTTP1Writes$", "./benchmarks"],
                       cwd=ROOT, check=True)
        subprocess.run(["go", "build", "-o", work / "cli", "./cmd/alela"], cwd=ROOT, check=True)
        # Pass the overlay only to the fixture build. Build the client, the
        # default Alela server and the CLI itself with the normal toolchain.
        env = dict(os.environ, GOOS="linux", CGO_ENABLED="0", GOFLAGS=f'"{flag}"')
        subprocess.run([work / "cli", "build", "-o", out / "server-8k", "benchmarks/ssr/go"],
                       cwd=ROOT, env=env, check=True)


if __name__ == "__main__":
    main()
