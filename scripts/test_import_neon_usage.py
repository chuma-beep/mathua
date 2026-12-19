import contextlib
import importlib.util
import io
import os
import pathlib
import sqlite3
import subprocess
import unittest
from unittest import mock

MODULE_PATH = pathlib.Path(__file__).with_name("import_neon_usage.py")
SPEC = importlib.util.spec_from_file_location("import_neon_usage", MODULE_PATH)
IMPORTER = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(IMPORTER)


def sample_payload():
    return {
        "projects": [
            {
                "project_id": "delicate-dawn-54854667",
                "periods": [
                    {
                        "period_id": "period-1",
                        "period_plan": "launch",
                        "period_start": "2026-12-01T00:00:00Z",
                        "consumption": [
                            {
                                "timeframe_start": "2026-12-14T00:00:00Z",
                                "timeframe_end": "2026-12-15T00:00:00Z",
                                "metrics": [
                                    {"metric_name": "compute_unit_seconds", "value": 84},
                                    {
                                        "metric_name": "public_network_transfer_bytes",
                                        "value": 100,
                                    },
                                    {
                                        "metric_name": "root_branch_bytes_month",
                                        "value": 1000,
                                    },
                                ],
                            },
                            {
                                "timeframe_start": "2026-12-15T00:00:00Z",
                                "timeframe_end": "2026-12-16T00:00:00Z",
                                "metrics": [
                                    {"metric_name": "compute_unit_seconds", "value": 236},
                                    {
                                        "metric_name": "public_network_transfer_bytes",
                                        "value": 2184,
                                    },
                                    {
                                        "metric_name": "root_branch_bytes_month",
                                        "value": 2000,
                                    },
                                ],
                            },
                        ],
                    }
                ],
            },
            {
                "project_id": "quiet-snow-71788278",
                "periods": [
                    {
                        "period_id": "period-2",
                        "period_plan": "launch",
                        "period_start": "2026-12-01T00:00:00Z",
                        "consumption": [
                            {
                                "timeframe_start": "2026-12-14T00:00:00Z",
                                "timeframe_end": "2026-12-15T00:00:00Z",
                                "metrics": [
                                    {"metric_name": "compute_unit_seconds", "value": 10},
                                    {
                                        "metric_name": "public_network_transfer_bytes",
                                        "value": 50,
                                    },
                                    {
                                        "metric_name": "root_branch_bytes_month",
                                        "value": 500,
                                    },
                                ],
                            }
                        ],
                    }
                ],
            },
        ]
    }


class MetricMappingTest(unittest.TestCase):
    def test_metric_mapping(self):
        self.assertEqual(
            IMPORTER.METRIC_MAP,
            {
                "compute_unit_seconds": ("compute_cu_seconds", "cu_seconds"),
                "public_network_transfer_bytes": (
                    "public_network_transfer_bytes",
                    "bytes",
                ),
                "root_branch_bytes_month": ("root_branch_bytes_month", "bytes"),
            },
        )

    def test_record_hash_matches_go_vectors(self):
        vectors = [
            (
                (
                    "neon",
                    "postgres",
                    "compute_cu_seconds",
                    "2026-12-14",
                    "2026-12-15",
                    "cu_seconds",
                    "neon_consumption_history_v2",
                    84.0,
                ),
                "c29f3478126e9b07b89a5bdb0eac6f85",
            ),
            (
                (
                    "neon",
                    "postgres",
                    "public_network_transfer_bytes",
                    "2026-12-14",
                    "2026-12-15",
                    "bytes",
                    "neon_consumption_history_v2",
                    1414.0,
                ),
                "1778a85861ad1bfcd8b241f9895dbcdc",
            ),
            (
                (
                    "neon",
                    "postgres",
                    "compute_cu_seconds",
                    "2026-12-15",
                    "2026-12-16",
                    "cu_seconds",
                    "neon_consumption_history_v2",
                    123.5,
                ),
                "3a1e1a8acc45ed026631ce4aca96db23",
            ),
        ]
        for parts, expected in vectors:
            with self.subTest(expected=expected):
                self.assertEqual(IMPORTER.record_hash(*parts), expected)
                self.assertEqual(IMPORTER.format_value(parts[-1]), f"{parts[-1]:.6f}")

    def test_hash_lowercases_provider_and_uses_nul_separator(self):
        upper = IMPORTER.record_hash(
            "Neon",
            "postgres",
            "compute_cu_seconds",
            "2026-12-14",
            "2026-12-15",
            "cu_seconds",
            "neon_consumption_history_v2",
            84.0,
        )
        self.assertEqual(upper, "c29f3478126e9b07b89a5bdb0eac6f85")

    def test_boundary_hash_parts_do_not_run_together(self):
        first = IMPORTER.hash_infra_record(("ab", "c"))
        second = IMPORTER.hash_infra_record(("a", "bc"))
        self.assertNotEqual(first, second)


class ParseTest(unittest.TestCase):
    def test_multiple_days_and_projects_are_mapped_and_summed(self):
        result = IMPORTER.parse_consumption_history(sample_payload())
        self.assertEqual(result.skipped, ())
        self.assertEqual(len(result.rows), 6)
        by_key = {
            (row.period_start, row.metric): row for row in result.rows
        }
        self.assertEqual(
            by_key[("2026-12-14", "compute_cu_seconds")].value,
            94.0,
        )
        self.assertEqual(
            by_key[("2026-12-14", "compute_cu_seconds")].period_end,
            "2026-12-15",
        )
        self.assertEqual(
            by_key[("2026-12-14", "compute_cu_seconds")].unit,
            "cu_seconds",
        )
        self.assertEqual(
            by_key[("2026-12-14", "public_network_transfer_bytes")].value,
            150.0,
        )
        self.assertEqual(
            by_key[("2026-12-14", "public_network_transfer_bytes")].unit,
            "bytes",
        )
        self.assertEqual(
            by_key[("2026-12-14", "root_branch_bytes_month")].value,
            1500.0,
        )
        self.assertEqual(
            by_key[("2026-12-14", "root_branch_bytes_month")].unit,
            "bytes",
        )
        self.assertEqual(
            by_key[("2026-12-15", "compute_cu_seconds")].value,
            236.0,
        )
        for row in result.rows:
            self.assertEqual(row.provider, "neon")
            self.assertEqual(row.resource, "postgres")
            self.assertEqual(row.source, "neon_consumption_history_v2")
            self.assertEqual(
                row.record_hash,
                IMPORTER.record_hash(
                    row.provider,
                    row.resource,
                    row.metric,
                    row.period_start,
                    row.period_end,
                    row.unit,
                    row.source,
                    row.value,
                ),
            )
        self.assertEqual(
            result.rows,
            tuple(sorted(result.rows, key=IMPORTER.UsageRow.sort_key)),
        )

    def test_malformed_and_unknown_entries_are_skipped(self):
        payload = {
            "projects": [
                "not-an-object",
                {"periods": []},
                {
                    "project_id": "good-project",
                    "periods": [
                        "not-a-period",
                        {"consumption": "not-a-list"},
                        {
                            "consumption": [
                                "not-a-timeframe",
                                {
                                    "timeframe_start": "not-a-date",
                                    "timeframe_end": "2026-12-15T00:00:00Z",
                                    "metrics": [],
                                },
                                {
                                    "timeframe_start": "2026-12-16T00:00:00Z",
                                    "timeframe_end": "2026-12-15T00:00:00Z",
                                    "metrics": [],
                                },
                                {
                                    "timeframe_start": "2026-12-14T00:00:00Z",
                                    "timeframe_end": "2026-12-15T00:00:00Z",
                                    "metrics": [
                                        {"metric_name": "unknown_metric", "value": 9},
                                        {"metric_name": "compute_unit_seconds"},
                                        {
                                            "metric_name": "compute_unit_seconds",
                                            "value": "bad",
                                        },
                                        {
                                            "metric_name": "compute_unit_seconds",
                                            "value": -1,
                                        },
                                        {
                                            "metric_name": "public_network_transfer_bytes",
                                            "value": True,
                                        },
                                        {
                                            "metric_name": "root_branch_bytes_month",
                                            "value": None,
                                        },
                                        "not-a-metric",
                                        {
                                            "metric_name": "compute_unit_seconds",
                                            "value": 84,
                                        },
                                    ],
                                },
                            ]
                        },
                    ],
                },
            ]
        }
        result = IMPORTER.parse_consumption_history(payload)
        self.assertEqual(len(result.rows), 1)
        row = result.rows[0]
        self.assertEqual(row.metric, "compute_cu_seconds")
        self.assertEqual(row.value, 84.0)
        self.assertEqual(row.period_start, "2026-12-14")
        self.assertEqual(row.period_end, "2026-12-15")
        joined = "\n".join(result.skipped)
        self.assertIn("unknown metric skipped: unknown_metric", joined)
        self.assertIn("malformed value skipped for compute_unit_seconds", joined)
        self.assertIn("malformed timeframe", joined)
        self.assertIn("malformed project entry", joined)

    def test_invalid_top_level_response_raises(self):
        with self.assertRaises(ValueError):
            IMPORTER.parse_consumption_history([])
        with self.assertRaises(ValueError):
            IMPORTER.parse_consumption_history({"periods": []})

    def test_order_of_input_does_not_change_rows_or_sql(self):
        original = IMPORTER.parse_consumption_history(sample_payload())
        payload = sample_payload()
        payload["projects"].reverse()
        for project in payload["projects"]:
            for period in project["periods"]:
                period["consumption"].reverse()
                for timeframe in period["consumption"]:
                    timeframe["metrics"].reverse()
        reordered = IMPORTER.parse_consumption_history(payload)
        self.assertEqual(original.rows, reordered.rows)
        self.assertEqual(
            IMPORTER.build_insert_sql(original.rows),
            IMPORTER.build_insert_sql(reordered.rows),
        )


class SqlTest(unittest.TestCase):
    def test_insert_sql_is_deterministic_and_idempotent(self):
        result = IMPORTER.parse_consumption_history(sample_payload())
        sql = IMPORTER.build_insert_sql(result.rows)
        self.assertEqual(sql, IMPORTER.build_insert_sql(list(reversed(result.rows))))
        self.assertIn("ON CONFLICT (record_hash) DO NOTHING", sql)
        self.assertTrue(sql.startswith("BEGIN;\n"))
        self.assertTrue(sql.endswith("COMMIT;\n"))

        conn = sqlite3.connect(":memory:")
        try:
            conn.execute(
                """
                CREATE TABLE infra_usage_samples (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    provider TEXT NOT NULL,
                    resource TEXT NOT NULL,
                    metric TEXT NOT NULL,
                    period_start TEXT NOT NULL,
                    period_end TEXT NOT NULL,
                    value REAL NOT NULL DEFAULT 0,
                    unit TEXT NOT NULL DEFAULT '',
                    source TEXT NOT NULL DEFAULT '',
                    record_hash TEXT NOT NULL UNIQUE,
                    imported_at INTEGER NOT NULL DEFAULT 0
                )
                """
            )
            conn.executescript(sql)
            first = conn.execute(
                "SELECT COUNT(*), SUM(value) FROM infra_usage_samples"
            ).fetchone()
            conn.executescript(sql)
            second = conn.execute(
                "SELECT COUNT(*), SUM(value) FROM infra_usage_samples"
            ).fetchone()
            self.assertEqual(first, second)
            self.assertEqual(first[0], 6)

            kept_hash = result.rows[0].record_hash
            conn.execute(
                "UPDATE infra_usage_samples SET value = 999 WHERE record_hash = ?",
                (kept_hash,),
            )
            conn.commit()
            conn.executescript(sql)
            row = conn.execute(
                "SELECT value FROM infra_usage_samples WHERE record_hash = ?",
                (kept_hash,),
            ).fetchone()
            self.assertEqual(row[0], 999)
        finally:
            conn.close()

    def test_empty_sql_is_empty(self):
        self.assertEqual(IMPORTER.build_insert_sql([]), "")

    def test_sql_quotes_strings(self):
        self.assertEqual(IMPORTER.sql_quote("o'hare"), "'o''hare'")
        with self.assertRaises(ValueError):
            IMPORTER.sql_quote("bad\x00value")


class CommandAndInputTest(unittest.TestCase):
    def test_api_command_uses_daily_granularity_and_all_metrics(self):
        command = IMPORTER.build_neon_api_command(
            ["neon"],
            org_id="org-example",
            project_ids=["delicate-dawn-54854667"],
            from_day=IMPORTER.parse_day("2026-12-14", "--from"),
            to_day=IMPORTER.parse_day("2026-12-19", "--to"),
        )
        self.assertEqual(command[:3], ["neon", "api", "/consumption_history/v2/projects"])
        self.assertIn("org_id=org-example", command)
        self.assertIn("project_ids=delicate-dawn-54854667", command)
        self.assertIn("from=2026-12-14T00:00:00Z", command)
        self.assertIn("to=2026-12-19T00:00:00Z", command)
        self.assertIn("granularity=daily", command)
        self.assertIn(
            "metrics="
            "compute_unit_seconds,public_network_transfer_bytes,root_branch_bytes_month",
            command,
        )
        self.assertEqual(command[-2:], ["-o", "json"])
        self.assertNotIn("NEON_API_KEY", " ".join(command))

    def test_api_command_supports_cursor(self):
        command = IMPORTER.build_neon_api_command(
            ["neon"],
            org_id="org-example",
            project_ids=["delicate-dawn-54854667"],
            from_day=IMPORTER.parse_day("2026-12-14", "--from"),
            to_day=IMPORTER.parse_day("2026-12-19", "--to"),
            cursor="delicate-dawn-54854667",
        )
        self.assertIn("cursor=delicate-dawn-54854667", command)

    def test_psql_command_defaults_and_override(self):
        default = IMPORTER.build_psql_command(
            branch="production", neon_command=["neon"]
        )
        self.assertEqual(
            default,
            [
                "neon",
                "psql",
                "production",
                "--",
                "-X",
                "-v",
                "ON_ERROR_STOP=1",
                "-f",
                "-",
            ],
        )
        targeted = IMPORTER.build_psql_command(
            branch="production",
            neon_command=["neon"],
            target_project_id="delicate-dawn-54854667",
        )
        self.assertIn("--project-id", targeted)
        self.assertIn("delicate-dawn-54854667", targeted)
        custom = IMPORTER.build_psql_command(
            branch="production", neon_command=["neon"], psql_command=["psql"]
        )
        self.assertEqual(custom, ["psql"])

    def test_input_validation(self):
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.normalize_org_id("")
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.normalize_org_id("Bad Org")
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.normalize_project_ids([])
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.normalize_project_ids(["Bad_ID"])
        self.assertEqual(
            IMPORTER.normalize_project_ids(["b-project, a-project"]),
            ["a-project", "b-project"],
        )
        self.assertEqual(
            IMPORTER.normalize_project_ids(None, "env-a, env-b"),
            ["env-a", "env-b"],
        )
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.validate_date_range("2026-12-19", "2026-12-18")
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.parse_day("not-a-date", "--from")
        start, end = IMPORTER.validate_date_range(
            "2026-12-14T15:30:00Z", "2026-12-15"
        )
        self.assertEqual(start.isoformat(), "2026-12-14")
        self.assertEqual(end.isoformat(), "2026-12-15")
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.build_psql_command(branch="-bad", neon_command=["neon"])

    def test_redaction_hides_tokens_and_connection_strings(self):
        text = (
            "authorization: Bearer topsecret "
            "postgres://user:pass@example/db password=hunter2 tokenvalue"
        )
        safe = IMPORTER.redact_sensitive(text, ["tokenvalue"])
        self.assertNotIn("topsecret", safe)
        self.assertNotIn("user:pass", safe)
        self.assertNotIn("hunter2", safe)
        self.assertNotIn("tokenvalue", safe)

    def test_apply_error_redacts_credentials(self):
        fake = subprocess.CompletedProcess(
            args=["psql"],
            returncode=1,
            stdout="",
            stderr="could not connect postgres://u:secret@host/db",
        )
        with mock.patch.object(IMPORTER.subprocess, "run", return_value=fake):
            with self.assertRaises(RuntimeError) as caught:
                IMPORTER.apply_sql(["psql"], "select 1;", 5)
        self.assertNotIn("u:secret", str(caught.exception))
        self.assertIn("[REDACTED]", str(caught.exception))

    def test_main_dry_run_and_apply(self):
        payload = sample_payload()
        env = {"NEON_ORG_ID": "org-example", "NEON_PROJECT_ID": "delicate-dawn-54854667"}
        with mock.patch.dict(os.environ, env, clear=False):
            with mock.patch.object(
                IMPORTER, "fetch_consumption_history", return_value=payload
            ) as fetch:
                out = io.StringIO()
                with contextlib.redirect_stdout(out):
                    code = IMPORTER.main(["--from", "2026-12-14", "--to", "2026-12-16"])
                self.assertEqual(code, 0)
                self.assertIn("mode=dry-run", out.getvalue())
                self.assertIn("rows=6", out.getvalue())
                fetch.assert_called_once()

            with mock.patch.object(
                IMPORTER, "fetch_consumption_history", return_value=payload
            ):
                with mock.patch.object(IMPORTER, "apply_sql") as apply:
                    out = io.StringIO()
                    with contextlib.redirect_stdout(out):
                        code = IMPORTER.main(
                            [
                                "--from",
                                "2026-12-14",
                                "--to",
                                "2026-12-16",
                                "--apply",
                            ]
                        )
                    self.assertEqual(code, 0)
                    self.assertIn("mode=apply", out.getvalue())
                    self.assertEqual(apply.call_count, 1)
                    command, sql, _timeout = apply.call_args[0]
                    self.assertEqual(command[:3], ["neon", "psql", "production"])
                    self.assertIn("ON CONFLICT (record_hash) DO NOTHING", sql)
                    self.assertIn("apply: sent 6 row(s)", out.getvalue())


if __name__ == "__main__":
    unittest.main()
