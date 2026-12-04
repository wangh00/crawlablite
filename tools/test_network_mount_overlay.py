"""Isolated Linux/Bash/Compose config tests. Never creates a container or a mount."""
from pathlib import Path
import hashlib
import json
import shutil
import stat
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
HOST_ROOT = "/var/lib/crawlablite-host/mounts"
CANONICAL = "/mnt/crawlablite"
LEGACY = "/mnt/storage"


class MountOverlayTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="crawlablite-mount-overlay-")
        self.root = Path(self.temp.name)
        (self.root / "scripts").mkdir()
        shutil.copyfile(ROOT / "scripts/generate-network-mounts.sh", self.root / "scripts/generate-network-mounts.sh")
        self.output = self.root / "docker-compose.mounts.generated.yml"

    def tearDown(self):
        self.temp.cleanup()

    def generate(self, mode="0", check=True):
        return subprocess.run(["bash", "scripts/generate-network-mounts.sh", str(mode)], cwd=self.root, text=True, capture_output=True, check=check)

    def config(self, names):
        # Only validates YAML. No Docker daemon action, service startup or NAS I/O.
        fixture = self.root / "fixture.yml"
        fixture.write_text("services:\n" + "".join(f"  {name}:\n    image: fixture:never-started\n" for name in names), encoding="utf-8")
        output = subprocess.check_output(["docker", "compose", "--project-directory", str(self.root), "-f", str(fixture), "-f", str(self.output), "config", "--format", "json"], cwd=self.root, text=True)
        return json.loads(output)["services"]

    def assert_consumer_aliases(self, service):
        self.assertEqual(service["environment"]["CRAWLABLITE_MOUNTS_ROOT"], CANONICAL)
        mounts = {v["target"]: v for v in service["volumes"]}
        for name in [CANONICAL, LEGACY]:
            self.assertEqual(mounts[name]["source"], HOST_ROOT)
            self.assertTrue(mounts[name]["read_only"])
            self.assertEqual(mounts[name]["bind"]["propagation"], "rslave")
            self.assertEqual(mounts[name]["bind"]["recursive"], "writable")
            self.assertFalse(mounts[name]["bind"]["create_host_path"])

    def test_master_canonical_root_and_readonly_legacy_alias(self):
        self.generate()
        master = self.config(["master"])["master"]
        self.assertEqual(master["environment"]["CRAWLABLITE_MOUNTS_ROOT"], CANONICAL)
        mounts = {v["target"]: v for v in master["volumes"]}
        self.assertEqual(mounts[CANONICAL]["source"], HOST_ROOT)
        self.assertEqual(mounts[CANONICAL]["bind"]["propagation"], "rshared")
        self.assertEqual(mounts[LEGACY]["source"], HOST_ROOT)
        self.assertTrue(mounts[LEGACY]["read_only"])
        self.assertEqual(mounts[LEGACY]["bind"]["propagation"], "rslave")
        self.assertEqual(mounts[LEGACY]["bind"]["recursive"], "writable")
        self.assertEqual(mounts["/var/lib/crawlablite-mount-state"]["source"], "/var/lib/crawlablite-host/mount-state")
        self.assertEqual(mounts["/var/lib/crawlablite-mount-runtime"]["source"], "/var/lib/crawlablite-host/mount-runtime")
        self.assertEqual(stat.S_IMODE(self.output.stat().st_mode), 0o600)

    def test_same_host_workers_have_both_roots_without_mount_privileges(self):
        self.generate("2")
        services = self.config(["master", "worker-1", "worker-2"])
        self.assertEqual(set(services), {"master", "worker-1", "worker-2"})
        for name in ["worker-1", "worker-2"]:
            worker = services[name]
            self.assert_consumer_aliases(worker)
            self.assertNotIn("cap_add", worker)
            self.assertNotIn("CRAWLABLITE_MOUNTS_STATE", worker["environment"])
            self.assertFalse(any(v["target"] == "/var/lib/crawlablite-mount-state" for v in worker["volumes"]))

    def test_standalone_worker_consumes_aliases_without_creating_a_controller(self):
        self.generate("worker")
        services = self.config(["worker"])
        self.assertEqual(set(services), {"worker"})
        self.assert_consumer_aliases(services["worker"])

    def test_regeneration_deterministic_and_invalid_input_preserves_overlay(self):
        self.generate("2")
        before = self.output.read_bytes()
        self.generate("2")
        self.assertEqual(hashlib.sha256(self.output.read_bytes()).digest(), hashlib.sha256(before).digest())
        for mode in ["-1", "65", "01", "2;touch forged", "../other", "arbitrary"]:
            self.assertNotEqual(self.generate(mode, check=False).returncode, 0)
            self.assertEqual(self.output.read_bytes(), before)
        self.assertFalse((self.root / "forged").exists())


if __name__ == "__main__":
    unittest.main(verbosity=2)
