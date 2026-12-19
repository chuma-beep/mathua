#!/usr/bin/env python3
"""Import Neon consumption history into Mathua's infra_usage_samples table.

The script fetches daily project consumption metrics from Neon's
``/consumption_history/v2/projects`` endpoint through the Neon CLI, maps the
metrics to the names used by ``infra_usage_samples``, computes the same
idempotent record hash as ``storage.hashInfraRecord`` and either prints a
dry-run summary or applies the deterministic insert SQL.

Authentication and credentials
------------------------------
This script never reads or prints the Neon API key itself. By default it runs
``neon api /consumption_history/v2/projects ...``. The Neon CLI reads
``NEON_API_KEY`` from the environment or the operator's Neon credential profile.
The token is not placed in the command line, the SQL or the summary.

For ``--apply`` the script pipes the SQL to ``neon psql <branch> -- ...``. The
branch defaults to ``production``. Use ``--target-project-id`` to pass a Neon
project id to the CLI. Use ``--psql-command`` to override the target with another
psql-compatible command that reads SQL from stdin. Connection strings and token
values are redacted from error output.

Multiple projects
-----------------
If the API response contains more than one project for the same metric and
timeframe, the values are summed. ``infra_usage_samples`` has no project column
and the record hash has no project component, so summing keeps the import
deterministic and avoids silently dropping one project's usage. A single
project returns the same value the API reported.

Examples
--------
Dry-run for one project and date range::

    NEON_ORG_ID=org-example \\
    NEON_PROJECT_ID=delicate-dawn-54854667 \\
    python3 scripts/import_neon_usage.py --from 2026-12-14 --to 2026-12-19

Apply to the production branch::

    python3 scripts/import_neon_usage.py \\
        --org-id org-example --project-id delicate-dawn-54854667 \\
        --from 2026-12-14 --to 2026-12-19 --apply

Dry-run and apply are safe to rerun. Existing rows are left unchanged by
``ON CONFLICT (record_hash) DO NOTHING``.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import math
import os
import re
import shlex
import subprocess
import sys
from dataclasses import dataclass
from datetime import date, datetime, timezone
from typing import Any, Iterable, Mapping, Sequence

PROVIDER = "neon"
RESOURCE = "postgres"
SOURCE = "neon_consumption_history_v2"
GRANULARITY = "daily"
API_PATH = "/consumption_history/v2/projects"

# Neon metric name -> (Mathua metric name, unit) in request order.
METRIC_MAP: dict[str, tuple[str, str]] = {
    "compute_unit_seconds": ("compute_cu_seconds", "cu_seconds"),
    "public_network_transfer_bytes": ("public_network_transfer_bytes", "bytes"),
    "root_branch_bytes_month": ("root_branch_bytes_month", "bytes"),
}
API_METRICS = tuple(METRIC_MAP)
DEFAULT_PAGE_LIMIT = 100
MAX_PROJECT_IDS = 100

ID_RE = re.compile(r"^[a-z0-9-]{1,60}$")
DATE_RE = re.compile(r"^\d{4}-\d{2}-\d{2}$")
PERIOD_RE = re.compile(r"^(\d{4}-\d{2}-\d{2})(?:[T ].*)?$")
MAX_ERROR_DETAIL = 1200


class ImportInputError(ValueError):
    """Raised when operator input is invalid."""


@dataclass(frozen=True)
class UsageRow:
    provider: str
    resource: str
    metric: str
    period_start: str
    period_end: str
    value: float
    unit: str
    source: str
    record_hash: str

    def sort_key(self) -> tuple[str, str, str, str, str, str]:
        return (
            self.period_start,
            self.period_end,
            self.provider,
            self.resource,
            self.metric,
            self.unit,
        )


@dataclass(frozen=True)
class ParseResult:
    rows: tuple[UsageRow, ...]
    skipped: tuple[str, ...]


def format_value(value: float) -> str:
    """Format a sample value the way storage.hashInfraRecord does."""
    return f"{float(value):.6f}"


def hash_infra_record(parts: Iterable[str]) -> str:
    """Match internal/storage/usage.go hashInfraRecord byte for byte."""
    digest = hashlib.sha256()
    for part in parts:
        digest.update(part.encode("utf-8"))
        digest.update(b"\x00")
    return digest.hexdigest()[:32]


def record_hash(
    provider: str,
    resource: str,
    metric: str,
    period_start: str,
    period_end: str,
    unit: str,
    source: str,
    value: float,
) -> str:
    return hash_infra_record(
        (
            provider.strip().lower(),
            resource.strip(),
            metric.strip(),
            period_start.strip(),
            period_end.strip(),
            unit.strip(),
            source.strip(),
            format_value(value),
        )
    )


def validate_identifier(value: str, label: str) -> str:
    text = value.strip()
    if not text or not ID_RE.fullmatch(text):
        raise ImportInputError(f"{label} must match [a-z0-9-] and be 1-60 characters")
    return text


def split_list(values: Sequence[str] | None, env_value: str) -> list[str]:
    raw: list[str] = []
    if values:
        raw.extend(values)
    elif env_value.strip():
        raw.append(env_value)
    result: list[str] = []
    for item in raw:
        for part in item.split(","):
            stripped = part.strip()
            if stripped and stripped not in result:
                result.append(stripped)
    return result


def normalize_project_ids(
    values: Sequence[str] | None, env_value: str = ""
) -> list[str]:
    project_ids = split_list(values, env_value)
    if not project_ids:
        raise ImportInputError(
            "--project-id or NEON_PROJECT_ID is required (one or more project ids)"
        )
    if len(project_ids) > MAX_PROJECT_IDS:
        raise ImportInputError(
            f"at most {MAX_PROJECT_IDS} project ids may be requested at once"
        )
    normalized = [
        validate_identifier(project_id, "project id") for project_id in project_ids
    ]
    if len(set(normalized)) != len(normalized):
        raise ImportInputError("project ids must be unique")
    return sorted(normalized)


def normalize_org_id(value: str) -> str:
    if not value.strip():
        raise ImportInputError("--org-id or NEON_ORG_ID is required")
    return validate_identifier(value, "org id")


def parse_day(raw: str, label: str) -> date:
    text = raw.strip()
    if not text:
        raise ImportInputError(f"{label} must be YYYY-MM-DD or an RFC 3339 timestamp")
    if DATE_RE.fullmatch(text):
        try:
            return date.fromisoformat(text)
        except ValueError as exc:
            raise ImportInputError(f"{label} is not a valid date: {text}") from exc
    candidate = text[:-1] + "+00:00" if text.endswith(("Z", "z")) else text
    try:
        parsed = datetime.fromisoformat(candidate)
    except ValueError as exc:
        raise ImportInputError(
            f"{label} must be YYYY-MM-DD or an RFC 3339 timestamp"
        ) from exc
    if parsed.tzinfo is None:
        parsed = parsed.replace(tzinfo=timezone.utc)
    return parsed.astimezone(timezone.utc).date()


def validate_date_range(from_raw: str, to_raw: str) -> tuple[date, date]:
    start = parse_day(from_raw, "--from")
    end = parse_day(to_raw, "--to")
    if end < start:
        raise ImportInputError("--to must not be earlier than --from")
    return start, end


def parse_period_day(raw: Any) -> str | None:
    if not isinstance(raw, str):
        return None
    match = PERIOD_RE.fullmatch(raw)
    if not match:
        return None
    day = raw[:10]
    try:
        date.fromisoformat(day)
    except ValueError:
        return None
    return day


def parse_metric_value(raw: Any) -> float | None:
    if isinstance(raw, bool) or raw is None:
        return None
    if not isinstance(raw, (int, float)):
        return None
    try:
        value = float(raw)
    except (OverflowError, ValueError):
        return None
    if not math.isfinite(value) or value < 0:
        return None
    return value


def parse_consumption_history(payload: Any) -> ParseResult:
    """Convert a Neon consumption history response into deterministic rows.

    Malformed entries and unknown metrics are skipped and reported. Values for
    the same mapped metric and timeframe are summed across projects.
    """
    if not isinstance(payload, Mapping):
        raise ValueError("Neon API response must be a JSON object")
    projects = payload.get("projects")
    if not isinstance(projects, list):
        raise ValueError("Neon API response is missing a projects array")

    totals: dict[tuple[str, str, str], float] = {}
    skipped: list[str] = []

    for project in projects:
        if not isinstance(project, Mapping):
            skipped.append("malformed project entry: not an object")
            continue
        project_id = project.get("project_id")
        if not isinstance(project_id, str) or not ID_RE.fullmatch(project_id):
            skipped.append("malformed project entry: invalid project_id")
            continue
        periods = project.get("periods")
        if not isinstance(periods, list):
            skipped.append(f"malformed project {project_id}: periods is not an array")
            continue
        for period in periods:
            if not isinstance(period, Mapping):
                skipped.append(f"malformed period in project {project_id}: not an object")
                continue
            consumption = period.get("consumption")
            if not isinstance(consumption, list):
                skipped.append(
                    f"malformed period in project {project_id}: consumption is not an array"
                )
                continue
            for timeframe in consumption:
                if not isinstance(timeframe, Mapping):
                    skipped.append(
                        f"malformed timeframe in project {project_id}: not an object"
                    )
                    continue
                period_start = parse_period_day(timeframe.get("timeframe_start"))
                period_end = parse_period_day(timeframe.get("timeframe_end"))
                if period_start is None or period_end is None:
                    skipped.append(
                        f"malformed timeframe in project {project_id}: invalid timeframe boundary"
                    )
                    continue
                if period_end < period_start:
                    skipped.append(
                        f"malformed timeframe in project {project_id}: timeframe_end precedes timeframe_start"
                    )
                    continue
                metrics = timeframe.get("metrics")
                if not isinstance(metrics, list):
                    skipped.append(
                        f"malformed timeframe in project {project_id}: metrics is not an array"
                    )
                    continue
                for metric in metrics:
                    if not isinstance(metric, Mapping):
                        skipped.append(
                            f"malformed metric in project {project_id}: not an object"
                        )
                        continue
                    metric_name = metric.get("metric_name")
                    if not isinstance(metric_name, str):
                        skipped.append(
                            f"malformed metric in project {project_id}: missing metric_name"
                        )
                        continue
                    if metric_name not in METRIC_MAP:
                        skipped.append(f"unknown metric skipped: {metric_name}")
                        continue
                    value = parse_metric_value(metric.get("value"))
                    if value is None:
                        skipped.append(
                            f"malformed value skipped for {metric_name} in project {project_id}"
                        )
                        continue
                    key = (metric_name, period_start, period_end)
                    totals[key] = totals.get(key, 0.0) + value

    rows: list[UsageRow] = []
    for (api_metric, period_start, period_end), value in totals.items():
        mapped_metric, unit = METRIC_MAP[api_metric]
        row_hash = record_hash(
            PROVIDER,
            RESOURCE,
            mapped_metric,
            period_start,
            period_end,
            unit,
            SOURCE,
            value,
        )
        rows.append(
            UsageRow(
                provider=PROVIDER,
                resource=RESOURCE,
                metric=mapped_metric,
                period_start=period_start,
                period_end=period_end,
                value=value,
                unit=unit,
                source=SOURCE,
                record_hash=row_hash,
            )
        )
    rows.sort(key=UsageRow.sort_key)
    skipped.sort()
    return ParseResult(rows=tuple(rows), skipped=tuple(skipped))


def iso_day(value: date) -> str:
    return f"{value.isoformat()}T00:00:00Z"


def build_neon_api_command(
    neon_command: Sequence[str],
    *,
    org_id: str,
    project_ids: Sequence[str],
    from_day: date,
    to_day: date,
    cursor: str | None = None,
    limit: int = DEFAULT_PAGE_LIMIT,
) -> list[str]:
    query: list[tuple[str, str]] = [
        ("org_id", org_id),
        ("project_ids", ",".join(project_ids)),
        ("from", iso_day(from_day)),
        ("to", iso_day(to_day)),
        ("granularity", GRANULARITY),
        ("metrics", ",".join(API_METRICS)),
        ("limit", str(limit)),
    ]
    if cursor:
        query.append(("cursor", cursor))
    command = [*neon_command, "api", API_PATH]
    for key, value in query:
        command.extend(["-Q", f"{key}={value}"])
    command.extend(["-o", "json"])
    return command


def redact_sensitive(text: str, secrets: Iterable[str] = ()) -> str:
    """Remove tokens and connection strings from operator-facing error text."""
    redacted = text
    candidates = [os.environ.get("NEON_API_KEY", ""), *secrets]
    for secret in candidates:
        if secret:
            redacted = redacted.replace(secret, "[REDACTED]")
    redacted = re.sub(
        r"(?i)(authorization\s*:\s*bearer\s+)\S+", r"\1[REDACTED]", redacted
    )
    redacted = re.sub(r"(?i)(bearer\s+)\S+", r"\1[REDACTED]", redacted)
    redacted = re.sub(
        r"(?i)(postgres(?:ql)?://)[^\s\"']+", r"\1[REDACTED]", redacted
    )
    redacted = re.sub(r"(?i)(password\s*=\s*)\S+", r"\1[REDACTED]", redacted)
    return redacted


def error_detail(stderr: str, stdout: str, secrets: Iterable[str] = ()) -> str:
    raw = (stderr or stdout or "").strip()
    if not raw:
        return ""
    safe = redact_sensitive(raw, secrets)
    if len(safe) > MAX_ERROR_DETAIL:
        safe = safe[:MAX_ERROR_DETAIL] + "..."
    return safe


def run_neon_api(
    neon_command: Sequence[str],
    *,
    org_id: str,
    project_ids: Sequence[str],
    from_day: date,
    to_day: date,
    cursor: str | None = None,
    limit: int = DEFAULT_PAGE_LIMIT,
    timeout: float,
) -> Any:
    command = build_neon_api_command(
        neon_command,
        org_id=org_id,
        project_ids=project_ids,
        from_day=from_day,
        to_day=to_day,
        cursor=cursor,
        limit=limit,
    )
    env = dict(os.environ)
    env["NO_COLOR"] = "1"
    try:
        completed = subprocess.run(
            command,
            capture_output=True,
            text=True,
            timeout=timeout,
            env=env,
            check=False,
        )
    except FileNotFoundError as exc:
        raise RuntimeError(f"Neon CLI not found: {neon_command[0]}") from exc
    except subprocess.TimeoutExpired as exc:
        raise RuntimeError("Neon API request timed out") from exc
    if completed.returncode != 0:
        detail = error_detail(completed.stderr, completed.stdout)
        suffix = f": {detail}" if detail else f" (exit {completed.returncode})"
        raise RuntimeError(f"Neon API request failed{suffix}")
    try:
        return json.loads(completed.stdout)
    except json.JSONDecodeError as exc:
        raise RuntimeError("Neon API returned invalid JSON") from exc


def fetch_consumption_history(
    neon_command: Sequence[str],
    *,
    org_id: str,
    project_ids: Sequence[str],
    from_day: date,
    to_day: date,
    timeout: float,
    limit: int = DEFAULT_PAGE_LIMIT,
) -> dict[str, Any]:
    projects: list[Any] = []
    cursor: str | None = None
    seen_cursors: set[str] = set()
    seen_project_ids: set[str] = set()

    for _ in range(MAX_PROJECT_IDS + 1):
        payload = run_neon_api(
            neon_command,
            org_id=org_id,
            project_ids=project_ids,
            from_day=from_day,
            to_day=to_day,
            cursor=cursor,
            limit=limit,
            timeout=timeout,
        )
        if not isinstance(payload, Mapping):
            raise RuntimeError("Neon API response must be a JSON object")
        page_projects = payload.get("projects")
        if not isinstance(page_projects, list):
            raise RuntimeError("Neon API response is missing a projects array")
        projects.extend(page_projects)
        for project in page_projects:
            if isinstance(project, Mapping):
                project_id = project.get("project_id")
                if isinstance(project_id, str):
                    seen_project_ids.add(project_id)
        if all(project_id in seen_project_ids for project_id in project_ids):
            break
        pagination = payload.get("pagination")
        next_cursor = (
            pagination.get("cursor") if isinstance(pagination, Mapping) else None
        )
        if (
            not isinstance(next_cursor, str)
            or not next_cursor
            or next_cursor in seen_cursors
            or not page_projects
        ):
            break
        seen_cursors.add(next_cursor)
        cursor = next_cursor
    return {"projects": projects}


def sql_quote(value: str) -> str:
    if "\x00" in value:
        raise ValueError("SQL literal cannot contain a NUL byte")
    return "'" + value.replace("'", "''") + "'"


def build_insert_sql(rows: Sequence[UsageRow]) -> str:
    ordered = sorted(rows, key=UsageRow.sort_key)
    if not ordered:
        return ""
    hashes = [row.record_hash for row in ordered]
    if len(set(hashes)) != len(hashes):
        raise ValueError("duplicate record_hash in rows; refusing nondeterministic SQL")
    values: list[str] = []
    for row in ordered:
        values.append(
            "("
            + ", ".join(
                [
                    sql_quote(row.provider),
                    sql_quote(row.resource),
                    sql_quote(row.metric),
                    sql_quote(row.period_start),
                    sql_quote(row.period_end),
                    format_value(row.value),
                    sql_quote(row.unit),
                    sql_quote(row.source),
                    sql_quote(row.record_hash),
                ]
            )
            + ")"
        )
    body = ",\n".join(f"    {value}" for value in values)
    return (
        "BEGIN;\n"
        "INSERT INTO infra_usage_samples\n"
        "    (provider, resource, metric, period_start, period_end, value, unit, source, record_hash)\n"
        "VALUES\n"
        f"{body}\n"
        "ON CONFLICT (record_hash) DO NOTHING;\n"
        "COMMIT;\n"
    )


def build_psql_command(
    *,
    branch: str,
    neon_command: Sequence[str],
    target_project_id: str = "",
    psql_command: Sequence[str] | None = None,
) -> list[str]:
    if psql_command:
        return list(psql_command)
    if not branch or branch.startswith("-") or any(ch.isspace() for ch in branch):
        raise ImportInputError("--branch must be a non-empty branch name or id")
    command = [*neon_command, "psql", branch]
    if target_project_id:
        command.extend(["--project-id", target_project_id])
    command.extend(["--", "-X", "-v", "ON_ERROR_STOP=1", "-f", "-"])
    return command


def apply_sql(command: Sequence[str], sql: str, timeout: float) -> None:
    if not sql:
        return
    env = dict(os.environ)
    env["NO_COLOR"] = "1"
    try:
        completed = subprocess.run(
            command,
            input=sql,
            capture_output=True,
            text=True,
            timeout=timeout,
            env=env,
            check=False,
        )
    except FileNotFoundError as exc:
        raise RuntimeError(f"psql command not found: {command[0]}") from exc
    except subprocess.TimeoutExpired as exc:
        raise RuntimeError("psql command timed out") from exc
    if completed.returncode != 0:
        detail = error_detail(completed.stderr, completed.stdout)
        suffix = f": {detail}" if detail else f" (exit {completed.returncode})"
        raise RuntimeError(f"psql apply failed{suffix}")


def format_summary(
    result: ParseResult,
    *,
    org_id: str,
    project_ids: Sequence[str],
    from_day: date,
    to_day: date,
    apply: bool,
    target: str,
) -> str:
    mode = "apply" if apply else "dry-run"
    skipped_counts: dict[str, int] = {}
    for reason in result.skipped:
        skipped_counts[reason] = skipped_counts.get(reason, 0) + 1
    lines = [
        f"mode={mode}",
        f"source={SOURCE}",
        f"provider={PROVIDER} resource={RESOURCE}",
        f"granularity={GRANULARITY} from={from_day.isoformat()} to={to_day.isoformat()}",
        f"org_id={org_id}",
        f"projects={','.join(project_ids)}",
        f"rows={len(result.rows)} skipped={len(result.skipped)}",
        f"target={target}",
    ]
    for row in sorted(result.rows, key=UsageRow.sort_key):
        lines.append(
            "row "
            f"{row.period_start}..{row.period_end} "
            f"{row.metric}={format_value(row.value)} unit={row.unit} "
            f"hash={row.record_hash}"
        )
    for reason, count in sorted(skipped_counts.items()):
        lines.append(f"skipped_count={count} reason={reason}")
    return "\n".join(lines)


def split_command(raw: str, label: str) -> list[str]:
    try:
        parts = shlex.split(raw)
    except ValueError as exc:
        raise ImportInputError(f"invalid {label}") from exc
    if not parts:
        raise ImportInputError(f"{label} must not be empty")
    return parts


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description=(
            "Import Neon daily consumption history into infra_usage_samples. "
            "Dry-run by default; pass --apply to insert idempotently."
        ),
        epilog=(
            "Authentication: runs `neon api ...`, which reads NEON_API_KEY from the "
            "environment or the Neon CLI credential profile. The script never prints "
            "API keys or connection strings. Apply runs `neon psql <branch> -- ...` "
            "unless --psql-command overrides the psql-compatible target."
        ),
        formatter_class=argparse.RawDescriptionHelpFormatter,
    )
    parser.add_argument(
        "--org-id",
        default=os.environ.get("NEON_ORG_ID", ""),
        help="Neon organization id (default: NEON_ORG_ID)",
    )
    parser.add_argument(
        "--project-id",
        action="append",
        default=None,
        help=(
            "Neon project id to import; may be repeated or comma-separated "
            "(default: NEON_PROJECT_ID)"
        ),
    )
    parser.add_argument(
        "--from",
        dest="from_day",
        required=True,
        help="Start date in UTC as YYYY-MM-DD or RFC 3339, sent as 00:00:00Z",
    )
    parser.add_argument(
        "--to",
        dest="to_day",
        required=True,
        help="End date in UTC as YYYY-MM-DD or RFC 3339, sent as 00:00:00Z",
    )
    parser.add_argument(
        "--apply",
        action="store_true",
        help="Execute the inserts instead of printing the dry-run summary",
    )
    parser.add_argument(
        "--branch",
        default="production",
        help="Neon branch for `neon psql` (default: production)",
    )
    parser.add_argument(
        "--target-project-id",
        default="",
        help="Optional Neon project id passed to `neon psql --project-id`",
    )
    parser.add_argument(
        "--neon-command",
        default="neon",
        help="Neon CLI executable or command prefix (default: neon)",
    )
    parser.add_argument(
        "--psql-command",
        default="",
        help=(
            "Override apply command with a psql-compatible command that reads SQL "
            "from stdin. Parsed with shell quoting; no shell expansion is performed."
        ),
    )
    parser.add_argument(
        "--timeout",
        type=float,
        default=60.0,
        help="Per-command timeout in seconds (default: 60)",
    )
    return parser


def main(argv: Sequence[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    try:
        org_id = normalize_org_id(args.org_id)
        project_ids = normalize_project_ids(
            args.project_id, os.environ.get("NEON_PROJECT_ID", "")
        )
        from_day, to_day = validate_date_range(args.from_day, args.to_day)
        if not math.isfinite(args.timeout) or args.timeout <= 0:
            raise ImportInputError("--timeout must be a positive number")
        neon_command = split_command(args.neon_command, "--neon-command")
        target_project_id = args.target_project_id.strip()
        if target_project_id:
            target_project_id = validate_identifier(
                target_project_id, "--target-project-id"
            )
        psql_command = (
            split_command(args.psql_command, "--psql-command")
            if args.psql_command.strip()
            else None
        )
        psql_argv = build_psql_command(
            branch=args.branch,
            neon_command=neon_command,
            target_project_id=target_project_id,
            psql_command=psql_command,
        )
    except ImportInputError as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 2

    if psql_command is not None:
        target = "custom psql command"
    else:
        target = f"neon psql {args.branch}"
    try:
        payload = fetch_consumption_history(
            neon_command,
            org_id=org_id,
            project_ids=project_ids,
            from_day=from_day,
            to_day=to_day,
            timeout=args.timeout,
        )
        result = parse_consumption_history(payload)
        summary = format_summary(
            result,
            org_id=org_id,
            project_ids=project_ids,
            from_day=from_day,
            to_day=to_day,
            apply=bool(args.apply),
            target=target,
        )
        print(summary)
        if args.apply:
            sql = build_insert_sql(result.rows)
            if not result.rows:
                print("apply: no rows to insert")
                return 0
            apply_sql(psql_argv, sql, args.timeout)
            print(f"apply: sent {len(result.rows)} row(s) to {target}")
        else:
            print(f"dry-run: {len(result.rows)} row(s) ready; pass --apply to insert")
        return 0
    except (ImportInputError, ValueError, RuntimeError) as exc:
        safe = redact_sensitive(str(exc))
        print(f"error: {safe}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
