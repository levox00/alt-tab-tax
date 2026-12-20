"""Compare Windows stdio servers. Requires Python and psutil, no live clients touched."""
import argparse
import json
from pathlib import Path
import statistics
import subprocess
import threading
import time

import psutil


def sample(path, exercise):
    with subprocess.Popen([str(path.resolve()), "--mcp"], stdin=subprocess.PIPE,
                          stdout=subprocess.PIPE, creationflags=subprocess.CREATE_NO_WINDOW,
                          text=True, encoding="utf-8") as child:
        timer = threading.Timer(20, child.kill)
        timer.start()
        try:
            def send(method, params, request_id=None):
                message = dict(jsonrpc="2.0", method=method, params=params)
                if request_id is not None:
                    message["id"] = request_id
                child.stdin.write(json.dumps(message) + "\n")
                child.stdin.flush()
                if request_id is not None:
                    reply = json.loads(child.stdout.readline())
                    assert reply.get("id") == request_id and "error" not in reply, reply
                    return reply["result"]

            info = send("initialize", dict(protocolVersion="2025-11-25", capabilities={},
                        clientInfo=dict(name="idle-test", version="1")), 1)["serverInfo"]
            send("notifications/initialized", {})
            assert any(t["name"] == "run_quiet" for t in send("tools/list", {}, 2)["tools"])
            if exercise:
                args = dict(program=str(path.resolve()), args=["--version"],
                            cwd=str(Path.cwd()), timeout_ms=5000)
                for i in range(10):
                    reply = send("tools/call", dict(name="run_quiet", arguments=args), 3 + i)
                    assert not reply.get("isError"), reply
            time.sleep(1)
            process = psutil.Process(child.pid)
            memory = process.memory_full_info()
            assert not process.children(), "launcher left running"
            child.stdin.close()
            assert child.wait(5) == 0
            return info["version"], memory.rss, memory.uss
        finally:
            timer.cancel()
            if child.poll() is None:
                child.kill()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binaries", type=Path, nargs="+")
    parser.add_argument("--runs", type=int, default=3)
    options = parser.parse_args()
    for executable in options.binaries:
        for warm in (False, True):
            rows = [sample(executable, warm) for _ in range(options.runs)]
            print(executable.name, rows[0][0], "after 10 calls" if warm else "idle",
                  "median MiB", {label: round(statistics.median(col)/2**20, 2)
                                 for label, col in zip(("RSS", "USS"), list(zip(*rows))[1:])})
