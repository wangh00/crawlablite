"""Linux local-file/lease tests; mountinfo is mocked, never a user's NAS."""
import json
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

from crawlablite import (mount_path, ConfigurationError, MountNotFoundError,
                         MountUnavailableError, MountReadOnlyError, AmbiguousMountError)
from crawlablite import mounts as sdk


class MountArgumentTests(unittest.TestCase):
    def test_invalid_arguments(self):
        for kwargs in ({}, {"key": "nas", "source": "//nas/share"}, {"key": "../x"},
                       {"key": "UPPER"}, {"key": 3}, {"key": ""}, {"key": "nas", "writable": 1},
                       {"source": "//nas/share/../secret"}, {"source": "//user:pass@nas/share"},
                       {"source": "//nas/share,vers=1.0"}, {"source": "//999.9.9.9/share"},
                       {"source": "//nas/share\u0085bad"}, {"source": 4}):
            with self.subTest(kwargs=kwargs), self.assertRaises(ConfigurationError):
                mount_path(**kwargs)

    def test_source_case_and_subdirectory(self):
        self.assertEqual(sdk._source(r"\\NAS\SHARE\Sub"), sdk._source("//nas/share/Sub/"))
        self.assertNotEqual(sdk._source("//nas/share/Sub"), sdk._source("//nas/share/sub"))
        self.assertNotEqual(sdk._source("//nas/straße"), sdk._source("//nas/STRASSE"))
        self.assertEqual(sdk._source("//nas/Straße"), sdk._source("//nas/STRAẞE"))

    def test_missing_runtime_never_falls_back(self):
        with patch.dict(os.environ, {}, clear=True), self.assertRaises(ConfigurationError):
            mount_path("nas")


@unittest.skipUnless(sys.platform == "linux", "requires actual Linux flock/O_NOFOLLOW")
class MountRuntimeTests(unittest.TestCase):
    def setUp(self):
        import fcntl
        self.fcntl = fcntl
        self.temp = tempfile.TemporaryDirectory(prefix="sdk-mount-local-fixture-")
        self.addCleanup(self.temp.cleanup)
        self.base = Path(self.temp.name)
        self.root, self.runtime = self.base / "storage", self.base / "runtime"
        self.root.mkdir()
        self.runtime.mkdir()
        self.session = "a" * 32
        self.owner = (self.runtime / "owner.lock").open("w+b")
        self.owner.write(self.session.encode())
        self.owner.flush()
        self.fcntl.flock(self.owner.fileno(), self.fcntl.LOCK_EX | self.fcntl.LOCK_NB)
        self.addCleanup(self.owner.close)
        (self.runtime / "usage.lock").touch()
        info = self.root.stat()
        self.catalog = {"version": 1, "catalog_version": 1, "session": self.session,
                        "identity": f'{sdk._BOOT_ID.read_text(encoding="ascii").strip()}:{info.st_dev}:{info.st_ino}',
                        "server_id": "fixture-server", "ready": True,
                        "mounts": [{"key": "nas_shared", "alias": "nas-directory", "source": "//nas/shared", "read_only": False}]}
        self.kernel = [dict(target=str(self.root), source="/dev/local", root="/", fs="ext4", ro=True),
                       dict(target=str(self.root / "nas-directory"), source="//nas/shared", root="/", fs="cifs", ro=False)]
        self.publish()
        env = patch.dict(os.environ, {"CRAWLABLITE_MOUNT_ROOT": str(self.root), "CRAWLABLITE_MOUNT_RUNTIME": str(self.runtime)})
        env.start()
        self.addCleanup(env.stop)
        p = patch.object(sdk, "_mounts", side_effect=lambda: self.kernel)
        p.start()
        self.addCleanup(p.stop)

    def publish(self):
        tmp = self.runtime / "new.json"
        tmp.write_text(json.dumps(self.catalog), encoding="utf-8")
        tmp.replace(self.runtime / "ready.json")

    def test_resolve_key_and_unc_no_nas_io(self):
        wanted = self.root / "nas-directory"
        self.assertEqual(mount_path("nas_shared", writable=True), wanted)
        self.assertEqual(mount_path(source=r"\\NAS\SHARED"), wanted)
        self.assertIsInstance(mount_path("nas_shared"), Path)
        self.assertFalse(wanted.exists(), "SDK created a local fallback directory")

    def test_dynamic_mapping_no_cache(self):
        with self.assertRaises(MountNotFoundError):
            mount_path("new_share")
        self.catalog["mounts"].append({"key": "new_share", "alias": "second", "source": "//nas/other", "read_only": False})
        self.kernel.append(dict(target=str(self.root / "second"), source="//nas/other", root="/", fs="cifs", ro=False))
        self.publish()
        self.assertEqual(mount_path("new_share"), self.root / "second")
        self.catalog["mounts"].pop()
        self.publish()
        with self.assertRaises(MountNotFoundError):
            mount_path("new_share")

    def test_stable_key_directory_rename(self):
        self.catalog["mounts"][0]["alias"] = "renamed"
        self.kernel[1]["target"] = str(self.root / "renamed")
        self.publish()
        self.assertEqual(mount_path("nas_shared"), self.root / "renamed")

    def test_ambiguous_source_requires_key(self):
        self.catalog["mounts"].append({**self.catalog["mounts"][0], "key": "duplicate_source", "alias": "other"})
        self.publish()
        with self.assertRaises(AmbiguousMountError):
            mount_path(source="//nas/shared")
        self.assertEqual(mount_path("nas_shared"), self.root / "nas-directory")

    def test_read_only(self):
        self.catalog["mounts"][0]["read_only"] = True
        self.kernel[1]["ro"] = True
        self.publish()
        self.assertEqual(mount_path("nas_shared"), self.root / "nas-directory")
        with self.assertRaises(MountReadOnlyError):
            mount_path("nas_shared", writable=True)

    def test_missing_foreign_or_stacked_mount_never_returns_local_path(self):
        original = [dict(m) for m in self.kernel]
        for change in ("missing", "wrong-source", "wrong-mode", "non-cifs", "stacked", "root-writable", "root-missing"):
            self.kernel = [dict(m) for m in original]
            if change == "missing": self.kernel.pop()
            if change == "wrong-source": self.kernel[1]["source"] = "//nas/not-the-share"
            if change == "wrong-mode": self.kernel[1]["ro"] = True
            if change == "non-cifs": self.kernel[1]["fs"] = "tmpfs"
            if change == "stacked": self.kernel.append(dict(self.kernel[1]))
            if change == "root-writable": self.kernel[0]["ro"] = False
            if change == "root-missing": self.kernel.pop(0)
            with self.subTest(change=change), self.assertRaises(MountUnavailableError):
                mount_path("nas_shared")

    def test_bind_subdirectory_exact_case(self):
        self.catalog["mounts"][0]["source"] = "//nas/shared/Sub Folder"
        self.kernel[1]["root"] = "/Sub Folder"
        self.publish()
        self.assertEqual(mount_path(source=r"\\nas\shared\Sub Folder"), self.root / "nas-directory")
        with self.assertRaises(MountNotFoundError):
            mount_path(source="//nas/shared/sub folder")

    def test_stale_catalogue_without_controller(self):
        self.fcntl.flock(self.owner.fileno(), self.fcntl.LOCK_UN)
        with self.assertRaisesRegex(MountUnavailableError, "stale catalogue"):
            mount_path("nas_shared")

    def test_usage_change_lock(self):
        with (self.runtime / "usage.lock").open("rb") as f:
            self.fcntl.flock(f.fileno(), self.fcntl.LOCK_EX | self.fcntl.LOCK_NB)
            with self.assertRaises(MountUnavailableError):
                mount_path("nas_shared")

    def test_wrong_host_session_not_ready_or_protocol(self):
        original = dict(self.catalog)
        for field, value in (("identity", "other-host"), ("session", "b" * 32), ("ready", False), ("version", True)):
            self.catalog = {**original, field: value}
            self.publish()
            with self.subTest(field=field), self.assertRaises(MountUnavailableError):
                mount_path("nas_shared")
        self.catalog = {**original, "catalog_version": 99}
        self.publish()
        with self.assertRaises(ConfigurationError):
            mount_path("nas_shared")

    def test_unsafe_catalog_or_symlink_rejected(self):
        for item in ({**self.catalog["mounts"][0], "alias": "../escape"},
                     {**self.catalog["mounts"][0], "read_only": 0}):
            original = self.catalog["mounts"]
            self.catalog["mounts"] = [item]
            self.publish()
            with self.assertRaises(MountUnavailableError):
                mount_path("nas_shared")
            self.catalog["mounts"] = original
        self.publish()
        name = self.runtime / "ready.json"
        saved = self.runtime / "saved.json"
        name.rename(saved)
        name.symlink_to(saved)
        with self.assertRaises(MountUnavailableError):
            mount_path("nas_shared")

    def test_json_duplicate_and_size_limit(self):
        name = self.runtime / "ready.json"
        for raw in ('{"version":1,"version":1}', '{' + ' ' * 65537):
            name.write_text(raw, encoding="utf-8")
            with self.assertRaises(MountUnavailableError):
                mount_path("nas_shared")

    def test_owner_restart_during_lookup(self):
        def changed():
            self.catalog["session"] = "b" * 32
            self.owner.seek(0)
            self.owner.write(b"b" * 32)
            self.owner.flush()
            self.publish()
            return self.kernel
        with patch.object(sdk, "_mounts", side_effect=changed), self.assertRaises(MountUnavailableError):
            mount_path("nas_shared")

    def test_mountinfo_real_parser_escaping(self):
        file = self.base / "mountinfo"
        file.write_text('17 1 0:1 /Sub\\040Folder /mnt/crawlablite/nas rw - cifs //nas/shared rw\n', encoding="utf-8")
        # _mounts is patched by setUp; invoke its unpatched implementation.
        with patch.object(sdk, "_MOUNTINFO", file):
            parsed = _PARSE_MOUNTS()
        self.assertEqual(parsed[0]["root"], "/Sub Folder")
        self.assertFalse(parsed[0]["ro"])


_PARSE_MOUNTS = sdk._mounts

if __name__ == "__main__":
    unittest.main(verbosity=2)
