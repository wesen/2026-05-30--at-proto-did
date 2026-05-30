#!/usr/bin/env python3
"""devctl plugin for atproto-did-explorer: Go backend + Vite frontend."""
import json
import sys


def emit(obj):
    sys.stdout.write(json.dumps(obj) + "\n")
    sys.stdout.flush()


def log(msg):
    sys.stderr.write(f"[atproto-did-explorer] {msg}\n")
    sys.stderr.flush()


# ── handshake ────────────────────────────────────────────────────────
emit({
    "type": "handshake",
    "protocol_version": "v2",
    "plugin_name": "atproto-did-explorer",
    "capabilities": {
        "ops": ["config.mutate", "validate.run", "launch.plan"],
    },
})

# ── main loop ────────────────────────────────────────────────────────
for line in sys.stdin:
    line = line.strip()
    if not line:
        continue

    try:
        req = json.loads(line)
    except json.JSONDecodeError as exc:
        log(f"invalid JSON: {exc}")
        continue

    rid = req.get("request_id", "")
    op = req.get("op", "")
    ctx = req.get("ctx") or {}
    inp = req.get("input") or {}

    dry_run = bool(ctx.get("dry_run", False))
    repo_root = ctx.get("repo_root", "")

    # ── config.mutate ────────────────────────────────────────────────
    if op == "config.mutate":
        emit({
            "type": "response",
            "request_id": rid,
            "ok": True,
            "output": {
                "config_patch": {
                    "set": {
                        "services.backend.port": 8090,
                        "services.backend.url": "http://127.0.0.1:8090",
                        "services.frontend.port": 5173,
                        "services.frontend.url": "http://127.0.0.1:5173",
                        "env.VITE_BACKEND_URL": "http://127.0.0.1:8090",
                    },
                    "unset": [],
                },
            },
        })

    # ── validate.run ────────────────────────────────────────────────
    elif op == "validate.run":
        import shutil

        errors = []
        warnings = []

        # Check Go
        if not shutil.which("go"):
            errors.append({
                "code": "E_MISSING_TOOL",
                "message": "go not found in PATH (required for backend)",
            })

        # Check Node/npm
        if not shutil.which("node"):
            errors.append({
                "code": "E_MISSING_TOOL",
                "message": "node not found in PATH (required for frontend dev server)",
            })

        # Check node_modules
        import os
        nm = os.path.join(repo_root, "frontend", "node_modules")
        if not os.path.isdir(nm):
            warnings.append({
                "code": "W_MISSING_DEPS",
                "message": "frontend/node_modules not found — run: cd frontend && npm install",
            })

        emit({
            "type": "response",
            "request_id": rid,
            "ok": True,
            "output": {
                "valid": len(errors) == 0,
                "errors": errors,
                "warnings": warnings,
            },
        })

    # ── launch.plan ──────────────────────────────────────────────────
    elif op == "launch.plan":
        log(f"launch.plan (repo_root={repo_root} dry_run={dry_run})")

        emit({
            "type": "response",
            "request_id": rid,
            "ok": True,
            "output": {
                "services": [
                    {
                        "name": "backend",
                        "cwd": ".",
                        "command": ["go", "run", "./cmd/server"],
                        "env": {"PORT": "8090"},
                        "health": {
                            "type": "http",
                            "url": "http://127.0.0.1:8090/api/health",
                            "timeout_ms": 15000,
                        },
                    },
                    {
                        "name": "frontend",
                        "cwd": "frontend",
                        "command": ["npx", "vite", "--host"],
                        "env": {},
                        "health": {
                            "type": "http",
                            "url": "http://127.0.0.1:5173/",
                            "timeout_ms": 15000,
                        },
                    },
                ],
            },
        })

    # ── unsupported ─────────────────────────────────────────────────
    else:
        emit({
            "type": "response",
            "request_id": rid,
            "ok": False,
            "error": {
                "code": "E_UNSUPPORTED",
                "message": f"unsupported op: {op}",
            },
        })
