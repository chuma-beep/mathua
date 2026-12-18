#!/usr/bin/env python3
"""Standalone HTTP wrapper around grading/sympy_service.py for horizontal scaling.

Run as an independently autoscaled service group when SYMPY_SERVICE_URL is set on
Mathua Go web replicas:

    python3 grading/sympy_http_server.py --port 8090

Endpoints:
    GET  /health -> 200 {"status":"ok"}
    POST /grade  -> 200 {"id":"1","correct":bool,"feedback":str}
"""

import argparse
import concurrent.futures
import json
import os
import socket
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import sympy_service

MAX_BODY_BYTES = 16 * 1024
GRADE_TIMEOUT_SECONDS = 2.0


def _make_handler(executor: concurrent.futures.ProcessPoolExecutor, auth_token: str, sem: threading.Semaphore):
    class SymPyHandler(BaseHTTPRequestHandler):
        protocol_version = "HTTP/1.1"

        def log_message(self, format, *args):
            return

        def _send_json(self, status: int, payload: dict):
            raw = json.dumps(payload).encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(raw)))
            self.end_headers()
            self.wfile.write(raw)

        def do_GET(self):
            if self.path == "/health":
                self._send_json(200, {"status": "ok"})
                return
            self._send_json(404, {"error": "not found"})

        def do_POST(self):
            if self.path != "/grade":
                self._send_json(404, {"error": "not found"})
                return
            if auth_token:
                got = self.headers.get("Authorization", "")
                if got != f"Bearer {auth_token}":
                    self._send_json(401, {"error": "unauthorized"})
                    return
            try:
                length = int(self.headers.get("Content-Length", "0"))
            except ValueError:
                self._send_json(400, {"error": "invalid content-length"})
                return
            if length <= 0 or length > MAX_BODY_BYTES:
                self._send_json(400, {"error": "invalid payload size"})
                return
            body = self.rfile.read(length)
            try:
                req = json.loads(body.decode("utf-8"))
                expected = str(req["expected"])
                answer = str(req["answer"])
                req_id = str(req.get("id", "1"))
            except Exception:
                self._send_json(400, {"error": "invalid json payload"})
                return

            if not sem.acquire(blocking=False):
                self._send_json(503, {"error": "sympy grader busy"})
                return
            try:
                fut = executor.submit(sympy_service.grade, expected, answer)
                correct, feedback = fut.result(timeout=GRADE_TIMEOUT_SECONDS)
                self._send_json(200, {"id": req_id, "correct": bool(correct), "feedback": feedback or ""})
            except concurrent.futures.TimeoutError:
                self._send_json(504, {"error": "grading timed out"})
            except Exception as ex:
                self._send_json(500, {"error": f"grader error: {ex}"})
            finally:
                sem.release()

    return SymPyHandler


def main():
    parser = argparse.ArgumentParser(description="Mathua standalone SymPy HTTP grader")
    parser.add_argument("--host", default=os.environ.get("SYMPY_HOST", "::"))
    parser.add_argument("--port", type=int, default=int(os.environ.get("SYMPY_PORT", "8090")))
    parser.add_argument("--workers", type=int, default=int(os.environ.get("SYMPY_WORKERS", str(os.cpu_count() or 2))))
    args = parser.parse_args()

    workers = max(1, min(args.workers, 32))
    auth_token = os.environ.get("SYMPY_AUTH_TOKEN", "").strip()
    sem = threading.Semaphore(workers * 4)

    class GraderHTTPServer(ThreadingHTTPServer):
        address_family = socket.AF_INET6 if ":" in args.host else socket.AF_INET

        def server_bind(self):
            if self.address_family == socket.AF_INET6:
                self.socket.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_V6ONLY, 0)
            super().server_bind()

    with concurrent.futures.ProcessPoolExecutor(max_workers=workers) as executor:
        server = GraderHTTPServer((args.host, args.port), _make_handler(executor, auth_token, sem))
        print(f"sympy http grader listening on {args.host}:{args.port} ({workers} workers)", flush=True)
        try:
            server.serve_forever()
        except KeyboardInterrupt:
            raise SystemExit(0)
        finally:
            server.server_close()


if __name__ == "__main__":
    main()
