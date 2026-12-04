import concurrent.futures
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
import threading
import time
import unittest
from unittest.mock import patch
import warnings

from crawlablite import Progress, ProgressConfig, report_progress, flush_progress


class Fixture:
    def __init__(self):
        self.gets = self.posts = 0
        self.snapshots = []
        self.mode = "ok"
        fixture = self

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args):
                pass

            def reply(self, code, value=None):
                self.send_response(code)
                self.send_header("Content-Type", "application/json")
                self.end_headers()
                self.wfile.write(json.dumps(value or {}).encode())

            def do_GET(self):
                fixture.gets += 1
                if self.headers.get("Authorization") != "Bearer " + "a" * 64:
                    return self.reply(401)
                if fixture.mode == "old":
                    return self.reply(404)
                if fixture.mode == "redirect":
                    self.send_response(302)
                    self.send_header("Location", "/never-follow")
                    self.end_headers()
                    return
                if fixture.mode == "badcap":
                    return self.reply(200, {"data": {"schema_versions": [99]}})
                versions = [1, 2] if fixture.mode == "future" else [True] if fixture.mode == "boolcap" else [1]
                self.reply(200, {"data": {"schema_versions": versions, "max_snapshot_bytes": 4096,
                                         "min_interval_seconds": 2}})

            def do_POST(self):
                fixture.posts += 1
                snapshot = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                fixture.snapshots.append(snapshot)
                if fixture.mode in ("unavailable", "transient"):
                    if fixture.mode == "unavailable" or fixture.posts == 1:
                        return self.reply(503)
                if fixture.mode == "cancelled":
                    return self.reply(410)
                if fixture.mode == "wrongack":
                    return self.reply(200, {"data": {"sequence": snapshot["sequence"] + 1, "accepted": False}})
                self.reply(200, {"data": {"sequence": snapshot["sequence"], "accepted": True}})

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()
        self.config = ProgressConfig("http://127.0.0.1:%d/task-progress/%s" %
                                     (self.server.server_port, "1" * 24), "a" * 64)

    def close(self):
        self.server.shutdown()
        self.server.server_close()
        self.thread.join()


class ProgressTests(unittest.TestCase):
    def setUp(self):
        self.warnings = warnings.catch_warnings(record=True)
        self.warnings.__enter__()
        warnings.simplefilter("always")
        self.fixture = Fixture()
        self.reporters = []

    def tearDown(self):
        for reporter in self.reporters:
            reporter.close(timeout=0)
        self.fixture.close()
        self.warnings.__exit__(None, None, None)

    def reporter(self, **kwargs):
        reporter = Progress(self.fixture.config, **kwargs)
        self.reporters.append(reporter)
        return reporter

    def test_real_negotiation_absolute_snapshot_and_unknown_total(self):
        reporter = self.reporter()
        self.assertEqual(reporter.status, "pending")
        self.assertEqual(self.fixture.gets, 0)
        self.assertTrue(reporter.report(completed=8, total=None, phase="discover", unit="页"))
        self.assertTrue(reporter.flush(timeout=2))
        self.assertEqual(reporter.status, "active")
        self.assertEqual(self.fixture.gets, 1)
        self.assertEqual(self.fixture.snapshots[0]["completed"], 8)
        self.assertIsNone(self.fixture.snapshots[0]["total"])
        self.assertNotIn("task_id", self.fixture.snapshots[0])
        self.assertGreater(reporter.last_acknowledged_sequence, 0)

    def test_threadsafe_advance_and_latest_slot_coalescing(self):
        reporter = self.reporter()
        reporter.start_phase("detail", total=400)
        self.assertTrue(reporter.flush(2))
        start = time.monotonic()
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
            list(pool.map(lambda _: reporter.advance(), range(400)))
        self.assertLess(time.monotonic() - start, 1)
        self.assertTrue(reporter.close(3.5))
        self.assertEqual(self.fixture.snapshots[-1]["completed"], 400)
        self.assertEqual(self.fixture.snapshots[-1]["sequence"], 401)
        self.assertLessEqual(self.fixture.posts, 3)
        self.assertFalse(hasattr(reporter, "_queue"))

    def test_final_failed_skipped_and_context_business_error(self):
        reporter = self.reporter()
        with self.assertRaisesRegex(RuntimeError, "business failure"):
            with reporter:
                reporter.start_phase("detail", total=3)
                reporter.advance(3, failed=1, skipped=1)
                raise RuntimeError("business failure")
        snapshot = self.fixture.snapshots[-1]
        self.assertEqual((snapshot["completed"], snapshot["failed"], snapshot["skipped"]), (3, 1, 1))
        self.assertNotIn("status", snapshot)

    def test_phase_switch_resets_and_closed_phases_are_rejected(self):
        reporter = self.reporter()
        reporter.start_phase("pages", total=1, unit="页")
        reporter.advance()
        reporter.start_phase("records", total=None, unit="条")
        reporter.advance(3)
        with self.assertRaises(ValueError):
            reporter.start_phase("pages", total=1)
        self.assertTrue(reporter.close(2))
        self.assertEqual(self.fixture.snapshots[-1]["phase"], "records")
        self.assertEqual(self.fixture.snapshots[-1]["completed"], 3)

    def test_parameter_errors_do_not_become_fake_success(self):
        reporter = self.reporter()
        for changes in ({"completed": True}, {"completed": -1}, {"total": 0}, {"phase": "../bad"},
                        {"unit": " "}, {"unit": "a\nb"}, {"phase_label": ""},
                        {"completed": 2**53}, {"failed": 2}, {"message": "中" * 161}):
            with self.subTest(changes=changes), self.assertRaises(ValueError):
                reporter.report(**{"completed": 1, "total": 2, **changes})
        reporter.report(completed=1, total=2)
        with self.assertRaises(ValueError):
            reporter.report(completed=0, total=2)
        with self.assertRaises(ValueError):
            reporter.report(completed=2, total=2, unit="different")
        with self.assertRaises(ValueError):
            reporter.advance(1, failed=2)
        with self.assertRaises(ValueError):
            reporter.flush(float("inf"))

    def test_disabled_and_missing_configuration_do_no_network(self):
        with patch.dict(os.environ, {}, clear=True), patch("urllib.request.build_opener") as opener:
            reporter = Progress()
            explicit = Progress(self.fixture.config, enabled=False)
            for item in (reporter, explicit):
                self.assertEqual(item.status, "disabled")
                self.assertFalse(item.report(completed=0, total=0))
                self.assertFalse(item.flush(0))
                self.assertFalse(item.close(0))
            opener.assert_not_called()

    def test_old_platform_bad_capability_redirect_and_terminal_disable(self):
        for mode in ("old", "badcap", "boolcap", "redirect", "cancelled", "wrongack"):
            self.fixture.mode = mode
            reporter = self.reporter()
            reporter.report(completed=1, total=2)
            self.assertFalse(reporter.flush(2))
            self.assertEqual(reporter.status, "unavailable")
            self.assertFalse(reporter.report(completed=2, total=2))
        self.assertEqual(self.fixture.gets, 6)  # Redirect did not follow /never-follow.

    def test_future_server_still_negotiates_v1(self):
        self.fixture.mode = "future"
        reporter = self.reporter()
        reporter.report(completed=0, total=None)
        self.assertTrue(reporter.flush(2))
        self.assertEqual(reporter.status, "active")

    def test_transient_failure_retries_complete_absolute_snapshot(self):
        self.fixture.mode = "transient"
        reporter = self.reporter()
        reporter.report(completed=2, total=3)
        self.assertTrue(reporter.flush(3.5))
        self.assertEqual(self.fixture.snapshots[0], self.fixture.snapshots[1])

    def test_persistent_transport_failure_is_bounded(self):
        self.fixture.mode = "unavailable"
        reporter = self.reporter()
        reporter.report(completed=0, total=None)
        self.assertFalse(reporter.flush(6))
        self.assertEqual(reporter.status, "unavailable")
        self.assertEqual(self.fixture.posts, 3)
        self.assertEqual(len(reporter._warned), 1)

    def test_close_has_deadline_and_fork_does_not_use_inherited_lock(self):
        reporter = self.reporter()
        reporter.report(completed=0, total=10)
        self.assertTrue(reporter.flush(2))
        reporter.advance()
        start = time.monotonic()
        self.assertFalse(reporter.close(0.01))
        self.assertLess(time.monotonic() - start, .3)
        reporter = self.reporter()
        with patch("crawlablite.progress.os.getpid", return_value=reporter._pid + 1):
            reporter._cv.acquire()
            try:
                self.assertFalse(reporter.report(completed=1, total=2))
                self.assertFalse(reporter.flush(0))
                self.assertFalse(reporter.close(0))
                self.assertEqual(reporter.status, "disabled")
            finally:
                reporter._cv.release()

    def test_config_secret_repr_and_invalid_configuration(self):
        self.assertNotIn("a" * 64, repr(self.fixture.config))
        for url in ("file:///tmp/task-progress/" + "1" * 24,
                    "http://user:secret@localhost/task-progress/" + "1" * 24,
                    self.fixture.config.url + "?secret=1", "http://localhost/other"):
            with self.assertRaises(ValueError):
                ProgressConfig(url, "a" * 64)
        with patch.dict(os.environ, {"CRAWLABLITE_PROGRESS_URL": "bad", "CRAWLABLITE_PROGRESS_TOKEN": "secret",
                                     "CRAWLABLITE_PROGRESS_SCHEMA_VERSION": "99"}, clear=True):
            reporter = Progress()
            self.assertEqual(reporter.status, "disabled")
            self.assertNotIn("secret", str(reporter._warned))

    def test_module_convenience_and_env_only_transport(self):
        import crawlablite.progress as module
        with patch.dict(os.environ, {"CRAWLABLITE_PROGRESS_URL": self.fixture.config.url,
                                     "CRAWLABLITE_PROGRESS_TOKEN": "a" * 64,
                                     "CRAWLABLITE_PROGRESS_SCHEMA_VERSION": "1",
                                     "HTTP_PROXY": "http://127.0.0.1:1"}, clear=True), patch.object(module, "_default", None):
            self.assertTrue(report_progress(completed=1, total=2))
            self.assertTrue(flush_progress(2))
            module._default.close(0)


if __name__ == "__main__":
    unittest.main()
