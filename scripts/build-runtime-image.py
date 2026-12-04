#!/usr/bin/env python3
"""Build independent runtime images from fixed environment + verified prebuilt files.

No pip/Go/npm executes on the prebuilt release path. Environment preparation
only exports a newly created, never-started container with no user mounts.
"""
import argparse
from contextlib import contextmanager
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
import uuid

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "tools"))
from docker_cache import docker, records, owned, prune_exact

ENV_LABEL = "org.crawlablite.runtime-environment"
DEFAULT_ENV = "crawlablite-runtime:node22-py311-sdk040-cifs1"
IMAGE_ID = re.compile(r"sha256:[a-f0-9]{64}")
REMOVED_TREES = ("app", "workspace", "data", "root/.crawlablite", "var/log/crawlablite",
                 "var/lib/apt/lists", "var/cache/apt/archives", "root/.cache")
REMOVED_FILES = ("usr/local/bin/crawlablite-server", "etc/hostname", "etc/hosts", "etc/resolv.conf")


def inspect(ref):
    return json.loads(docker("image", "inspect", ref))[0]


def sha(path):
    h = hashlib.sha256()
    with Path(path).open("rb") as f:
        for b in iter(lambda: f.read(1024 * 1024), b""):
            h.update(b)
    return h.hexdigest()


def normalized_name(name):
    while name.startswith("./"):
        name = name[2:]
    p = PurePosixPath(name)
    if p.is_absolute() or ".." in p.parts:
        raise ValueError("Unsafe archive path: " + name)
    return p.as_posix().rstrip("/")


def excluded(name):
    return (name in REMOVED_FILES or any(name == p or name.startswith(p + "/") for p in REMOVED_TREES)
            or name.startswith("tmp/") or name.startswith("var/tmp/"))


def filter_rootfs(source, output):
    kept = dropped = files = 0
    with tarfile.open(fileobj=source, mode="r|") as incoming, tarfile.open(fileobj=output, mode="w|") as target:
        for item in incoming:
            name = normalized_name(item.name)
            if excluded(name):
                dropped += 1
                continue
            # Device nodes and special mounts are recreated by Docker, not baked.
            if item.isdev() or item.isfifo():
                continue
            if item.islnk():
                link = normalized_name(item.linkname)
                if excluded(link):
                    raise ValueError("Kept hardlink points into removed payload")
            target.addfile(item, incoming.extractfile(item) if item.isfile() else None)
            kept += 1
            files += item.size if item.isfile() else 0
    return {"kept_entries": kept, "removed_entries": dropped, "kept_file_bytes": files}


def validate_base(info):
    assert info["Os"] == "linux" and info["Architecture"] == "amd64"
    labels = info.get("Config", {}).get("Labels") or {}
    assert labels.get(ENV_LABEL) == "1", "Use an environment base, not an application image"
    assert not info["Config"].get("Volumes"), "Environment must not declare user volumes"
    assert len(info["RootFS"]["Layers"]) <= 16, "Environment has an unexpected layer chain"


def prepare_environment(args):
    assert args.expected_source_image and IMAGE_ID.fullmatch(args.expected_source_image)
    src = inspect(args.prepare_environment_from)
    assert src["Id"] == args.expected_source_image, "Source image changed"
    assert src["Os"] == "linux" and src["Architecture"] == "amd64"
    assert not src["Config"].get("Volumes"), "Refusing an image with automatic volumes"
    try:
        existing = inspect(args.environment_image)
    except subprocess.CalledProcessError:
        existing = None
    assert existing is None, "Environment tag already exists; choose an explicit new tag"
    name = "crawlablite-env-export-" + uuid.uuid4().hex[:12]
    created = False
    with tempfile.TemporaryDirectory(prefix="environment-", dir=args.audit) as tmp:
        archive = Path(tmp) / "environment-rootfs.tar"
        try:
            docker("create", "--name", name, "--network", "none", "--entrypoint", "/bin/true", args.prepare_environment_from)
            created = True
            row = json.loads(docker("inspect", name))[0]
            assert not row["State"]["Running"] and not row["Mounts"] and row["Image"] == src["Id"]
            export = subprocess.Popen(["docker", "export", name], stdout=subprocess.PIPE)
            try:
                with archive.open("wb") as out:
                    summary = filter_rootfs(export.stdout, out)
                assert export.wait(timeout=120) == 0, "Rootfs export failed"
            finally:
                export.stdout.close()
                if export.poll() is None:
                    export.terminate()
                    export.wait(timeout=10)
            assert inspect(args.prepare_environment_from)["Id"] == src["Id"], "Source tag changed"
            changes = [
                "ENV PATH=/opt/crawlablite/venv/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
                "ENV PYTHONUNBUFFERED=1",
                "LABEL " + ENV_LABEL + "=1",
                "LABEL org.opencontainers.image.title=crawlablite-runtime-environment",
                "LABEL org.crawlablite.environment.source=" + src["Id"],
                "CMD [\"/bin/sh\"]",
            ]
            cmd = ["image", "import", "--platform", "linux/amd64"]
            for change in changes:
                cmd.extend(["--change", change])
            cmd.extend([str(archive), args.environment_image])
            docker(*cmd)
            base = inspect(args.environment_image)
            validate_base(base)
            assert len(base["RootFS"]["Layers"]) == 1
            summary.update(source_image=src["Id"], environment_image=base["Id"], rootfs_sha256=sha(archive))
            (args.audit / "environment-preparation.json").write_text(json.dumps(summary, indent=2))
        finally:
            if created:
                docker("rm", name)


def copy_tree(source, dest):
    if source.is_symlink():
        raise ValueError("Build input must not be a symlink: " + str(source))
    if source.is_dir():
        dest.mkdir(parents=True, exist_ok=True)
        dest.chmod(0o755)
        for p in sorted(source.iterdir()):
            if p.name not in {"__pycache__", "node_modules", "build", ".git"} and not p.name.endswith((".pyc", ".egg-info")):
                copy_tree(p, dest / p.name)
    else:
        assert source.is_file(), str(source)
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, dest)
        dest.chmod(0o644)


def content_mtime_ns(digest):
    # BuildKit's incremental local-source sync may compare size + mtime before
    # hashing. A release-wide constant can silently reuse a same-sized old file.
    # Stable content-derived timestamps preserve reuse without hiding changes;
    # image verification below is the final guard against stale input bytes.
    return 946684800_000000000 + int(digest[:16], 16) % 946684800_000000000


def image_file_manifest(manifest, backend, frontend):
    exact = {backend: "/usr/local/bin/crawlablite-server",
             "nginx/nginx.conf": "/etc/nginx/nginx.conf",
             "nginx/crawlablite.conf": "/etc/nginx/conf.d/crawlablite.conf",
             "skills/crawlablite-control/SKILL.md": "/app/skills/crawlablite-control/SKILL.md",
             "skills/crawlablite-control/scripts/client.py": "/app/skills/crawlablite-control/scripts/client.py"}
    trees = {frontend + "/": "/app/dist/", "backend/conf/": "/app/backend/conf/",
             "bin/": "/app/bin/", "tools/": "/app/tools/", "sdk/python/": "/app/sdk/python/",
             "skills/crawlablite-adapt/": "/app/skills/crawlablite-adapt/"}
    result = {}
    for path, digest in manifest.items():
        target = exact.get(path)
        if target is None:
            for prefix, destination in trees.items():
                if path.startswith(prefix):
                    target = destination + path[len(prefix):]
                    break
        if target is not None:
            assert target not in result, "Duplicate image destination"
            result[target] = digest
    assert result.get("/app/dist/index.html") == manifest[frontend + "/index.html"]
    assert result.get("/usr/local/bin/crawlablite-server") == manifest[backend]
    return result


def verify_image_files(image, manifest, backend, frontend):
    expected = image_file_manifest(manifest, backend, frontend)
    probe = ("import hashlib,json,pathlib,sys; m=json.load(sys.stdin); "
             "bad=[p for p,h in m.items() if not pathlib.Path(p).is_file() or "
             "hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()!=h]; "
             "print(json.dumps({'checked_files':len(m),'mismatches':bad})); sys.exit(bool(bad))")
    output = subprocess.check_output([
        "docker", "run", "--rm", "-i", "--network", "none", "--read-only",
        "--entrypoint", "python", image, "-I", "-B", "-c", probe,
    ], input=json.dumps(expected), text=True)
    result = json.loads(output)
    assert not result["mismatches"] and result["checked_files"] == len(expected), result
    return result


def verify_environment_sdk(image):
    # COPY /app/sdk/python does not replace the SDK installed in the fixed
    # environment. Refuse a stale base, including same-version source changes.
    import tomllib
    source = ROOT / "sdk/python"
    version = tomllib.loads((source / "pyproject.toml").read_text(encoding="utf-8"))["project"]["version"]
    expected = {"version": version, "files": {p.relative_to(source / "crawlablite").as_posix(): sha(p)
                for p in (source / "crawlablite").rglob("*.py")}}
    probe = ("import crawlablite,hashlib,importlib.metadata,json,pathlib,sys; m=json.load(sys.stdin); "
             "root=pathlib.Path(crawlablite.__file__).parent; "
             "bad=[p for p,h in m['files'].items() if not (root/p).is_file() or "
             "hashlib.sha256((root/p).read_bytes()).hexdigest()!=h]; "
             "print(json.dumps({'version':importlib.metadata.version('crawlablite-sdk'),"
             "'checked_files':len(m['files']),'mismatches':bad}))")
    output = subprocess.check_output([
        "docker", "run", "--rm", "-i", "--network", "none", "--read-only",
        "--entrypoint", "python", image, "-I", "-B", "-c", probe,
    ], input=json.dumps(expected), text=True)
    result = json.loads(output)
    if (result.get("version") != version or result.get("mismatches") != []
            or result.get("checked_files") != len(expected["files"])):
        raise RuntimeError("Environment contains a stale Python SDK. Rebuild the Dockerfile "
                           "crawlablite-runtime-environment target and pass its new immutable "
                           "reference using --environment-image. Expected SDK " + version)
    return result


def verify_environment_tools(image):
    # No packages may be installed in the network-disabled application build.
    required = ["mount.cifs", "nsenter", "mount", "umount", "python3"]
    probe = ("import json,shutil; "
             "print(json.dumps({p:shutil.which(p) for p in " + repr(required) + "}))")
    output = subprocess.check_output([
        "docker", "run", "--rm", "--network", "none", "--read-only",
        "--entrypoint", "python", image, "-I", "-B", "-c", probe,
    ], text=True)
    result = json.loads(output)
    if set(result) != set(required) or any(not result.get(p) for p in required):
        raise RuntimeError("Environment is missing mount tools. Rebuild the Dockerfile "
                           "crawlablite-runtime-environment target and pass its new reference "
                           "using --environment-image.")
    expected = {}
    for line in (ROOT / 'tools/yearbook/requirements.txt').read_text(encoding='utf-8').splitlines():
        if line and not line.startswith('#'):
            name, version = line.split('=='); expected[name] = version
    probe = ("import importlib.metadata as m,json; print(json.dumps({n:m.version(n) for n in "
             + repr(list(expected)) + "}))")
    try:
        versions = json.loads(subprocess.check_output([
            "docker", "run", "--rm", "--network", "none", "--read-only", "--entrypoint",
            "/opt/crawlablite/tools-venv/bin/python", image, "-I", "-B", "-c", probe,
        ], text=True))
    except (subprocess.CalledProcessError, ValueError) as e:
        raise RuntimeError("Environment lacks the built-in yearbook tool dependencies. Prepare a new "
                           "environment with scripts/Dockerfile.tools-environment and pass its immutable "
                           "reference using --environment-image. Do not install into crawler environments.") from e
    if versions != expected:
        raise RuntimeError("Built-in tool dependency versions differ from tools/yearbook/requirements.txt")
    result['yearbook_packages'] = versions
    return result


def prepare_context(context, backend, frontend):
    for rel in (backend, frontend):
        assert not PurePosixPath(rel).is_absolute() and ".." not in PurePosixPath(rel).parts and "\\" not in rel
        assert rel.startswith("deployment/")
        assert (ROOT / rel).resolve().is_relative_to(ROOT.resolve())
    binary = ROOT / backend
    with binary.open("rb") as f:
        header = f.read(20)
    assert len(header) == 20 and header[:5] == b"\x7fELF\x02" and header[5] == 1 and header[18:20] == b"\x3e\x00", "Need a Linux/amd64 executable"
    assert (ROOT / frontend / "index.html").is_file(), "Missing prebuilt UI"
    assert not list((ROOT / frontend).rglob("*.map")), "Do not ship source maps"
    for rel in ["Dockerfile", "backend/conf", "nginx", "bin", "tools", "sdk/python", "skills/crawlablite-control", "skills/crawlablite-adapt", backend, frontend]:
        copy_tree(ROOT / rel, context / rel)
    (context / backend).chmod(0o755)
    for p in (context / "bin").glob("*.sh"):
        p.chmod(0o755)
    epoch = int(os.environ.get("SOURCE_DATE_EPOCH", str(int((ROOT / "VERSION").stat().st_mtime))))
    assert epoch >= 0
    manifest = {p.relative_to(context).as_posix(): sha(p) for p in context.rglob("*") if p.is_file()}
    for p in sorted(context.rglob("*"), reverse=True):
        if p.is_file():
            stamp = content_mtime_ns(manifest[p.relative_to(context).as_posix()])
            os.utime(p, ns=(stamp, stamp), follow_symlinks=False)
        else:
            os.utime(p, (epoch, epoch), follow_symlinks=False)
    os.utime(context, (epoch, epoch))
    return manifest


@contextmanager
def fixed_context():
    # A random context path creates a new ~57MB local-source cache every build.
    # Serialize and reuse one path so BuildKit updates one mutable source cache.
    import fcntl
    artifact_root = (ROOT / "artifacts").resolve()
    context = artifact_root / "runtime-build-context"
    lock_path = artifact_root / "runtime-build-context.lock"
    flags = os.O_CREAT | os.O_RDWR | getattr(os, "O_NOFOLLOW", 0)
    fd = os.open(lock_path, flags, 0o600)
    created = False
    try:
        try:
            fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError as e:
            raise RuntimeError("Another runtime build owns this context") from e
        if context.exists() or context.is_symlink():
            raise RuntimeError("A stale build context exists; inspect it before removal: " + str(context))
        context.mkdir(mode=0o755)
        created = True
        yield context
    finally:
        if created:
            assert context.resolve() == artifact_root / "runtime-build-context"
            assert context.resolve().is_relative_to(artifact_root)
            shutil.rmtree(context)
        os.close(fd)


def trim_new_cache(before):
    pending = {x["ID"] for x in records() if x["ID"] not in before and x.get("Reclaimable") and owned(x)}
    reports = []
    # A child's removal can make a parent reclaimable only on the next pass.
    # Never expand the set to concurrently created or unrelated cache records.
    for _ in range(len(pending) + 1):
        eligible = {x["ID"] for x in records() if x["ID"] in pending and x.get("Reclaimable") and owned(x)}
        if not eligible:
            break
        report = prune_exact(eligible)
        reports.append(report)
        pending -= set(report["removed"])
        if not report["removed"]:
            break
    return {"passes": reports, "remaining": sorted(pending)}


def build(args):
    assert args.tag not in {"crawlablite:local", args.environment_image}, "Build a candidate, verify before deployment"
    base = inspect(args.environment_image)
    validate_base(base)
    tools_check = verify_environment_tools(base["Id"])
    (args.audit / "environment-tools.json").write_text(json.dumps(tools_check, indent=2))
    sdk_check = verify_environment_sdk(base["Id"])
    (args.audit / "environment-sdk.json").write_text(json.dumps(sdk_check, indent=2))
    # Read-only verification: a runtime base must not contain application/state.
    docker("run", "--rm", "--network", "none", "--read-only", "--entrypoint", "sh",
           args.environment_image, "-c", "test ! -e /app && test ! -e /usr/local/bin/crawlablite-server && test ! -e /root/.crawlablite")
    before = {x["ID"] for x in records()}
    with fixed_context() as context:
        manifest = prepare_context(context, args.backend, args.frontend)
        (args.audit / "build-inputs.json").write_text(json.dumps(manifest, indent=2))
        cmd = ["build", "--network=none", "--pull=false", "--progress=plain", "--target", "runtime-prebuilt-binary",
               "--build-arg", "SOURCE_DATE_EPOCH=" + os.environ.get("SOURCE_DATE_EPOCH", str(int((ROOT / "VERSION").stat().st_mtime))),
               "--build-arg", "RUNTIME_ENV_IMAGE=" + args.environment_image,
               "--build-arg", "RUNTIME_ENV_REF=" + args.environment_image,
               "--build-arg", "RUNTIME_ENV_ID=" + base["Id"],
               "--build-arg", "APP_VERSION=" + (ROOT / "VERSION").read_text().strip(),
               "--build-arg", "BACKEND_BINARY=" + args.backend,
               "--build-arg", "FRONTEND_ASSET_DIR=" + args.frontend,
               "-t", args.tag, str(context)]
        docker(*cmd, capture=False)
        assert inspect(args.environment_image)["Id"] == base["Id"], "Environment tag changed during build"
        image = inspect(args.tag)
        layers, base_layers = image["RootFS"]["Layers"], base["RootFS"]["Layers"]
        assert layers[:len(base_layers)] == base_layers
        assert len(layers) <= len(base_layers) + 12, "Unexpected additive release layers"
        verified = verify_image_files(image["Id"], manifest, args.backend, args.frontend)
        report = {"image": image["Id"], "tag": args.tag, "environment": base["Id"], "layers": len(layers),
                  "base_layers": len(base_layers), "backend_sha256": sha(ROOT / args.backend), "normalized_context": True,
                  "verified_image_files": verified["checked_files"], "all_image_files_match_inputs": True}
        (args.audit / "built-image.json").write_text(json.dumps(report, indent=2))
        if not args.keep_build_cache:
            (args.audit / "post-build-cache.json").write_text(json.dumps(trim_new_cache(before), indent=2))
        print(json.dumps(report))


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--environment-image", default=DEFAULT_ENV)
    p.add_argument("--prepare-environment-from")
    p.add_argument("--expected-source-image")
    p.add_argument("--environment-only", action="store_true")
    p.add_argument("--tag", default="crawlablite:build-candidate")
    p.add_argument("--backend", default="deployment/backend-0.2.33-20261203/crawlablite-server")
    p.add_argument("--frontend", default="deployment/frontend-0.2.33-20261203")
    p.add_argument("--audit", type=Path, required=True)
    p.add_argument("--keep-build-cache", action="store_true")
    args = p.parse_args()
    assert os.name == "posix", "Run against the Linux Docker host"
    args.audit = args.audit.resolve()
    assert args.audit.is_relative_to((ROOT / "artifacts").resolve()), "Audit must be inside repository artifacts"
    args.audit.mkdir(parents=True, exist_ok=True)
    if args.prepare_environment_from:
        prepare_environment(args)
    if not args.environment_only:
        build(args)


if __name__ == "__main__":
    main()
