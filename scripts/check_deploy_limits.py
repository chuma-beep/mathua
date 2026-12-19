#!/usr/bin/env python3
"""Reject an infrastructure configuration above the approved ceilings.

The repository cannot call the Fly or Neon control planes from application
code. This guard keeps a deploy from silently crossing the configured replica
and database-connection budgets; operator commands outside CI still need the
same review as any infrastructure change.
"""
from __future__ import annotations

import os
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
FLY_CONFIG = ROOT / "deploy" / "fly.scale.toml"
CI_WORKFLOW = ROOT / ".github" / "workflows" / "ci.yml"


def env_int(name: str, fallback: int) -> int:
    raw = os.environ.get(name, "").strip()
    if not raw:
        return fallback
    try:
        value = int(raw)
    except ValueError:
        return fallback
    return value if value >= 0 else fallback


def toml_int(text: str, key: str, fallback: int) -> int:
    match = re.search(rf"^\s*{re.escape(key)}\s*=\s*\"?(\d+)\"?", text, re.MULTILINE)
    return int(match.group(1)) if match else fallback


def scale_counts(text: str) -> tuple[int, int] | None:
    matches = re.findall(r"flyctl\s+scale\s+count\s+web=(\d+)\s+worker=(\d+)", text)
    if not matches:
        return None
    web, worker = matches[-1]
    return int(web), int(worker)


def main() -> int:
    if not FLY_CONFIG.exists() or not CI_WORKFLOW.exists():
        print("deploy limit check: missing deploy config or CI workflow", file=sys.stderr)
        return 2

    config = FLY_CONFIG.read_text()
    workflow = CI_WORKFLOW.read_text()
    max_web = env_int("MATHUA_MAX_WEB_REPLICAS", 16)
    max_worker = env_int("MATHUA_MAX_WORKER_REPLICAS", 1)
    max_connections = env_int("MATHUA_DB_CONNECTION_BUDGET", 400)
    max_open = toml_int(config, "MATHUA_DB_MAX_OPEN", 20)

    counts = scale_counts(workflow)
    if counts is None:
        print("deploy limit check: no flyctl scale count line found in CI", file=sys.stderr)
        return 2
    web, worker = counts

    errors: list[str] = []
    if web > max_web:
        errors.append(f"web replicas {web} exceed ceiling {max_web}")
    if worker > max_worker:
        errors.append(f"worker replicas {worker} exceed ceiling {max_worker}")
    if web < 1:
        errors.append("at least one web replica is required for production")
    connections = max_open * (web + worker)
    if connections > max_connections:
        errors.append(
            f"database connection budget {connections} ({max_open} open x {web + worker} processes) "
            f"exceeds ceiling {max_connections}"
        )
    if max_open < 1:
        errors.append("MATHUA_DB_MAX_OPEN must be positive")

    if errors:
        for err in errors:
            print(f"deploy limit check: {err}", file=sys.stderr)
        return 1
    print(
        f"deploy limit check: ok (web={web}/{max_web}, worker={worker}/{max_worker}, "
        f"db_connections={connections}/{max_connections})"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
