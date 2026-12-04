"""Offline regression: a copied SDK source tree must not mask a stale installed SDK."""
import importlib.util
import json
from pathlib import Path
import unittest
from unittest.mock import patch
import tomllib

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("runtime_image_builder", ROOT / "scripts/build-runtime-image.py")
builder = importlib.util.module_from_spec(spec)
spec.loader.exec_module(builder)


class EnvironmentSDKTests(unittest.TestCase):
    def check(self, version=None, mismatches=None, checked=None):
        expected_version = tomllib.loads((ROOT / "sdk/python/pyproject.toml").read_text(encoding="utf-8"))["project"]["version"]

        def probe(command, *, input, text):
            self.assertIn("--network", command)
            self.assertIn("none", command)
            self.assertIn("--read-only", command)
            self.assertIn("-I", command)
            manifest = json.loads(input)
            self.assertIn("progress.py", manifest["files"])
            self.assertIn("mounts.py", manifest["files"])
            self.assertEqual(manifest["version"], expected_version)
            return json.dumps({"version": version or expected_version, "mismatches": mismatches or [],
                               "checked_files": checked if checked is not None else len(manifest["files"])})

        with patch.object(builder.subprocess, "check_output", side_effect=probe):
            return builder.verify_environment_sdk("sha256:fixture")

    def test_current_installed_sdk_matches_source(self):
        self.assertEqual(self.check()["mismatches"], [])

    def test_old_sdk_base_is_rejected_before_build(self):
        with self.assertRaisesRegex(RuntimeError, "stale Python SDK"):
            self.check(version="0.2.0")

    def test_same_version_with_changed_source_is_rejected(self):
        with self.assertRaisesRegex(RuntimeError, "stale Python SDK"):
            self.check(mismatches=["progress.py"])

    def test_incomplete_probe_is_not_success(self):
        with self.assertRaises(RuntimeError):
            self.check(checked=0)


if __name__ == "__main__":
    unittest.main(verbosity=2)
