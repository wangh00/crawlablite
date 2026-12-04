import importlib.util
import io
import json
from pathlib import Path
import tarfile
import tempfile
import unittest
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("runtime_builder", ROOT / "scripts/build-runtime-image.py")
builder = importlib.util.module_from_spec(spec)
spec.loader.exec_module(builder)
import docker_cache as cache


class DockerStorageTests(unittest.TestCase):
    def tar(self, rows):
        data = io.BytesIO()
        with tarfile.open(fileobj=data, mode="w") as t:
            for name, payload in rows:
                i = tarfile.TarInfo(name); i.size = len(payload); i.mode = 0o644
                t.addfile(i, io.BytesIO(payload))
        data.seek(0)
        return data

    def test_rootfs_drops_app_private_paths_and_only_build_caches(self):
        source = self.tar([
            ("usr/bin/python3.11", b"python-same-ABI"),
            ("opt/crawlablite/venv/lib/pkg.py", b"library"),
            ("opt/crawlablite/wheels/sdk.whl", b"wheel"),
            ("usr/local/bin/crawlablite-server", b"old"),
            ("app/dist/old.js", b"old-ui"),
            ("root/.crawlablite/api-jwt.key", b"DO_NOT_COPY"),
            ("data/mongo/WiredTiger", b"DO_NOT_COPY"),
            ("var/lib/apt/lists/cache", b"cache"),
            ("etc/hosts", b"container-host"),
            ("etc/nginx/nginx.conf", b"keep-os-config"),
            ("tmp/leftover", b"temporary")])
        out = io.BytesIO()
        result = builder.filter_rootfs(source, out)
        out.seek(0)
        with tarfile.open(fileobj=out) as t:
            self.assertEqual(set(t.getnames()), {"usr/bin/python3.11", "opt/crawlablite/venv/lib/pkg.py",
                             "opt/crawlablite/wheels/sdk.whl", "etc/nginx/nginx.conf"})
            self.assertEqual(t.extractfile("usr/bin/python3.11").read(), b"python-same-ABI")
        self.assertEqual(result["removed_entries"], 7)

    def test_unsafe_archive_names_and_hardlinks_rejected(self):
        for name in ("../etc/shadow", "./../../escape", "/absolute"):
            with self.assertRaises(ValueError):
                builder.filter_rootfs(self.tar([(name, b"untrusted")]), io.BytesIO())
        s = io.BytesIO()
        with tarfile.open(fileobj=s, mode="w") as t:
            i = tarfile.TarInfo("usr/bin/alias"); i.type = tarfile.LNKTYPE
            i.linkname = "app/old-binary"; t.addfile(i)
        s.seek(0)
        with self.assertRaises(ValueError):
            builder.filter_rootfs(s, io.BytesIO())

    def test_environment_guard_rejects_application_and_volumes(self):
        base = {"Os": "linux", "Architecture": "amd64", "Config": {"Labels": {builder.ENV_LABEL: "1"}},
                "RootFS": {"Layers": ["base"]}}
        builder.validate_base(base)
        for mutate in [lambda x:x["Config"]["Labels"].update({builder.ENV_LABEL:"0"}),
                       lambda x:x["Config"].update(Volumes={"/data": {}}),
                       lambda x:x.update(Architecture="arm64"),
                       lambda x:x["RootFS"].update(Layers=["x"]*41)]:
            x = json.loads(json.dumps(base));mutate(x)
            with self.assertRaises(AssertionError):builder.validate_base(x)

    def test_mount_tools_must_exist_before_offline_application_build(self):
        tools = {p: "/usr/bin/" + p for p in ["mount.cifs", "nsenter", "mount", "umount", "python3"]}
        with patch.object(builder.subprocess, "check_output", return_value=json.dumps(tools)) as run:
            self.assertEqual(builder.verify_environment_tools("base"), tools)
            self.assertIn("--read-only", run.call_args.args[0])
            self.assertIn("none", run.call_args.args[0])
        for bad in [{**tools, "mount.cifs": None}, {}, {**tools, "unexpected": "/bin/tool"}]:
            with patch.object(builder.subprocess, "check_output", return_value=json.dumps(bad)):
                with self.assertRaisesRegex(RuntimeError, "missing mount tools"):
                    builder.verify_environment_tools("base")
        text = (ROOT / "Dockerfile").read_text()
        environment, application = text.split("AS crawlablite-runtime-files", 1)
        self.assertIn("ca-certificates cifs-utils util-linux", environment)
        self.assertNotIn("apt-get", application)

    def test_input_copy_is_normalized_and_rejects_symlinks(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);s=root/"source";d=root/"dest";s.mkdir()
            (s/"file.js").write_bytes(b"same-ui")
            (s/"__pycache__").mkdir();(s/"__pycache__/hidden.pyc").touch()
            builder.copy_tree(s,d)
            self.assertEqual((d/"file.js").read_bytes(),b"same-ui")
            self.assertFalse((d/"__pycache__").exists())
            try:(s/"link").symlink_to(s/"file.js")
            except OSError:return
            with self.assertRaises(ValueError):builder.copy_tree(s,root/"other")

    def test_cache_scope_and_exact_filter_not_global_prune(self):
        owned={"ID":"a"*20,"Reclaimable":True,"Description":"[crawlablite-runtime-files 1/4] COPY tools/ /app/tools/"}
        unrelated={"ID":"b"*20,"Reclaimable":True,"Description":"[another-project] private build"}
        self.assertTrue(cache.owned(owned));self.assertFalse(cache.owned(unrelated))
        calls=[]
        with patch.object(cache,"records",side_effect=[[owned,unrelated],[unrelated]]), \
             patch.object(cache,"docker",side_effect=lambda *args:calls.append(args) or "done"):
            report=cache.prune_exact([owned["ID"]])
        self.assertEqual(report["removed"],[owned["ID"]])
        self.assertIn("id~=^("+owned["ID"]+")$",calls[0])
        self.assertNotIn("volume",calls[0]);self.assertNotIn("image",calls[0])
        for bad in [unrelated,{**owned,"Reclaimable":False}]:
            with patch.object(cache,"records",return_value=[bad]),patch.object(cache,"docker") as run:
                with self.assertRaises(AssertionError):cache.prune_exact([bad["ID"]])
                run.assert_not_called()

    def test_same_length_content_changes_local_sync_timestamp(self):
        with tempfile.TemporaryDirectory() as tmp:
            p = Path(tmp) / "index.html"
            times = []
            for content in [b"index-old.js", b"index-new.js", b"index-new.js"]:
                p.write_bytes(content)
                stamp = builder.content_mtime_ns(builder.sha(p))
                import os
                os.utime(p, ns=(stamp, stamp))
                times.append(p.stat().st_mtime_ns)
            self.assertNotEqual(times[0], times[1])
            self.assertEqual(times[1], times[2])

    def test_postbuild_verifies_actual_image_bytes_not_just_local_input(self):
        backend = "deployment/backend-v26/server"
        frontend = "deployment/frontend-v26"
        manifest = {backend: "backend-hash", frontend + "/index.html": "ui-hash",
                    frontend + "/assets/main.js": "chunk-hash", "tools/a.py": "tool-hash",
                    "Dockerfile": "not-a-runtime-file"}
        expected = {"/usr/local/bin/crawlablite-server": "backend-hash",
                    "/app/dist/index.html": "ui-hash", "/app/dist/assets/main.js": "chunk-hash",
                    "/app/tools/a.py": "tool-hash"}
        self.assertEqual(builder.image_file_manifest(manifest, backend, frontend), expected)
        with patch.object(builder.subprocess, "check_output", return_value=json.dumps({
            "checked_files": 4, "mismatches": []})) as run:
            self.assertEqual(builder.verify_image_files("candidate", manifest, backend, frontend)["checked_files"], 4)
            self.assertEqual(json.loads(run.call_args.kwargs["input"]), expected)
            self.assertIn("--read-only", run.call_args.args[0])
            self.assertIn("--network", run.call_args.args[0])
        with patch.object(builder.subprocess, "check_output", return_value=json.dumps({
            "checked_files": 4, "mismatches": ["/app/dist/index.html"]})):
            with self.assertRaises(AssertionError):
                builder.verify_image_files("candidate", manifest, backend, frontend)

    def test_post_build_gc_repeats_without_expanding_to_concurrent_builds(self):
        rows=[{"ID":"new1","Reclaimable":True,"Description":"crawlablite backend"},
              {"ID":"new2","Reclaimable":True,"Description":"crawlablite UI"},
              {"ID":"previous","Reclaimable":True,"Description":"crawlablite old"}]
        later=rows+[{"ID":"concurrent","Reclaimable":True,"Description":"crawlablite other build"}]
        with patch.object(builder,"records",side_effect=[rows,later,later,later]), \
             patch.object(builder,"prune_exact",side_effect=[{"removed":["new2"]},{"removed":["new1"]}]) as prune:
            result=builder.trim_new_cache({"previous"})
        self.assertEqual(result["remaining"],[])
        self.assertEqual(prune.call_count,2)
        self.assertNotIn("concurrent",prune.call_args_list[0].args[0])
        self.assertNotIn("previous",prune.call_args_list[0].args[0])

    def test_dockerfile_does_not_stack_app_versions_or_chmod_copied_tree(self):
        text=(ROOT/"Dockerfile").read_text()
        self.assertNotIn("PREBUILT_RUNTIME_IMAGE",text)
        self.assertNotIn("FROM crawlablite:local",text)
        self.assertIn("FROM "+"$"+"{RUNTIME_ENV_IMAGE} AS crawlablite-runtime-files",text)
        self.assertIn("COPY --chmod=755 "+"$"+"{BACKEND_BINARY}",text)
        self.assertNotIn("RUN chmod",text)
        self.assertNotIn("RUN find /app/dist",text)
        self.assertNotIn("COPY --from=backend-build",text.split("AS runtime-prebuilt-binary")[1].split("AS runtime\n")[0])
        lite=(ROOT/"docker-compose.lite.yml").read_text()
        self.assertIn("target: runtime-prebuilt-binary",lite)


if __name__ == "__main__":
    unittest.main(verbosity=2)
