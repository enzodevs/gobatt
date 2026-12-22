"""Allocate local endpoints and publish Compose ports before another scaffold probes them."""

import fcntl
import hashlib
import os
from pathlib import Path
import re
import secrets
import socket
import subprocess
import sys


def configure(root, env, disposable=False):
    project = "gobatt-" + hashlib.sha256(os.fsencode(root.resolve())).hexdigest()[:24]
    sockets = []
    try:
        ports = {}
        for key in ("POSTGRES", "TIKA"):
            explicit = env.get("GOBATT_" + key + "_PORT")
            port = int(explicit) if explicit is not None else 0
            if explicit is not None and not 1 <= port <= 65535:
                raise ValueError("invalid " + key + " port")
            sock = socket.socket()
            sockets.append(sock)
            try:
                sock.bind(("127.0.0.1", port))
            except OSError:
                if explicit is not None:
                    raise
                sock.bind(("127.0.0.1", 0))
            ports[key] = sock.getsockname()[1]
        # Dev servers start later. Give each scaffold an ephemeral backend port rather
        # than pointing every Vite proxy at the first project's port 8080.
        backend = socket.socket()
        sockets.append(backend)
        backend.bind(("127.0.0.1", 0))
        values = {
            "5432": ports["POSTGRES"],
            "9998": ports["TIKA"],
            "8080": backend.getsockname()[1],
        }
        # One pass: an explicit port such as 49998 must never be rewritten again.
        text = re.sub(
            r"(?<=[=:])(5432|9998|8080)\b",
            lambda m: str(values[m[0]]),
            (root / ".env.example").read_text(),
        )
        if "TIKA_PORT=" not in text:
            text += f"TIKA_PORT={ports['TIKA']}\nTIKA_URL=http://127.0.0.1:{ports['TIKA']}\n"
        if disposable:  # The database goes away with the checkout: skip waiting for the disk.
            text += "POSTGRES_FSYNC=off\n"
        with open(root / ".env", "x", opener=lambda p, f: os.open(p, f, 0o600)) as out:
            out.write(f"COMPOSE_PROJECT_NAME={project}\n" + text + f"ACCOUNT_EMAIL_KEY={secrets.token_hex(32)}\n")
    finally:
        for sock in sockets:
            sock.close()
    return project


if __name__ == "__main__":
    # Serialize only port selection + Docker binding, not generation or the full gate.
    cache = Path.home() / ".cache/gobatt"
    cache.mkdir(mode=0o700, exist_ok=True, parents=True)
    with (cache / "ports.lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        name = configure(Path.cwd(), os.environ, "--disposable" in sys.argv[1:])
        subprocess.run(
            ["docker", "compose", "--env-file", ".env", "-p", name, "up", "-d"],
            check=True,
            env={
                k: v
                for k, v in os.environ.items()
                if k not in ("COMPOSE_PROJECT_NAME", "POSTGRES_PORT", "POSTGRES_FSYNC", "TIKA_PORT")
            },
        )
