"""Resolve this execution host's SMB mounts without credentials or HTTP calls."""
from contextlib import contextmanager
import errno
import ipaddress
import json
import os
from pathlib import Path
import posixpath
import re
import stat
import sys
import unicodedata

from .errors import (ConfigurationError, MountError, MountNotFoundError,
                     MountUnavailableError, MountReadOnlyError, AmbiguousMountError)

_KEY = re.compile(r"[a-z0-9][a-z0-9_-]{0,47}\Z", re.ASCII)
_SESSION = re.compile(r"[a-f0-9]{32}\Z", re.ASCII)
_MAX_CATALOG = 64 * 1024
_MOUNTINFO = Path("/proc/self/mountinfo")
_BOOT_ID = Path("/proc/sys/kernel/random/boot_id")


def _fold_name(value):
    # Match one-code-point case variants without turning e.g. 'ß' into 'ss'
    # and accidentally equating two different share names.
    out = []
    for char in value:
        folded = char.casefold()
        if len(folded) != 1:
            folded = char.lower()
        out.append(folded if len(folded) == 1 else char)
    return "".join(out)


def _source(value):
    if not isinstance(value, str):
        raise ValueError("Expected an SMB source")
    value = value.strip().replace("\\", "/")
    if len(value.encode("utf-8")) > 700 or not value.startswith("//"):
        raise ValueError("Expected //host/share or a UNC path")
    parts = value[2:].removesuffix("/").split("/")
    if (len(parts) < 2 or not re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9.-]{0,252}", parts[0])
            or ".." in parts[0] or any(unicodedata.category(c) == "Cc" for c in value)
            or any(p in ("", ".", "..") or p != p.strip()
                   or any(c in p for c in ',;?*:"<>|%') for p in parts[1:])):
        raise ValueError("Invalid SMB source")

    if not parts[0].strip("0123456789."):
        ipaddress.IPv4Address(parts[0])
    # SMB host/share names ignore case; subdirectories deliberately do not.
    return (parts[0].lower(), _fold_name(parts[1]), *parts[2:])


def _directory(value):
    if not value or not value.startswith("/") or posixpath.normpath(value) != value or "\x00" in value:
        raise ConfigurationError("Mount runtime requires canonical absolute paths injected by the platform")
    path = Path(value)
    # These are local management directories, never a NAS child or file probe.
    for part in reversed((path, *path.parents)):
        if not stat.S_ISDIR(part.lstat().st_mode):
            raise MountUnavailableError("Mount runtime directory is missing or is a symbolic link")
    return path


@contextmanager
def _local_file(path, limit):
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK | os.O_CLOEXEC)
    try:
        info = os.fstat(fd)
        if not stat.S_ISREG(info.st_mode) or info.st_size > limit:
            raise MountUnavailableError("Invalid mount runtime file")
        with os.fdopen(fd, "rb", closefd=False) as stream:
            yield stream
    finally:
        os.close(fd)


def _read(path, limit):
    with _local_file(path, limit) as stream:
        value = stream.read(limit + 1)
    if len(value) > limit:
        raise MountUnavailableError("Mount runtime file is too large")
    return value


def _unique_pairs(pairs):
    out = {}
    for key, value in pairs:
        if key in out:
            raise ValueError("Duplicate JSON field")
        out[key] = value
    return out


def _catalog(runtime, root):
    data = json.loads(_read(runtime / "ready.json", _MAX_CATALOG), object_pairs_hook=_unique_pairs)
    if not isinstance(data, dict) or type(data.get("version")) is not int or data["version"] != 1:
        raise MountUnavailableError("Unsupported mount runtime")
    if type(data.get("catalog_version")) is not int or data["catalog_version"] != 1:
        raise ConfigurationError("Mount lookup requires a platform release supporting mount catalog v1")
    session = data.get("session")
    if (data.get("ready") is not True or not isinstance(session, str) or not _SESSION.fullmatch(session)
            or _read(runtime / "owner.lock", 64).decode("ascii") != session):
        raise MountUnavailableError("Mount controller is not ready; check the Mounts page")
    info = root.stat()
    boot = _BOOT_ID.read_text(encoding="ascii").strip()
    if len(boot) != 36 or data.get("identity") != f"{boot}:{info.st_dev}:{info.st_ino}":
        raise MountUnavailableError("Mount catalogue belongs to a different host or directory")
    mounts = data.get("mounts")
    if not isinstance(mounts, list) or len(mounts) > 128:
        raise MountUnavailableError("Invalid mount catalogue")
    keys, aliases = set(), set()
    for item in mounts:
        if (not isinstance(item, dict) or not isinstance(item.get("key"), str)
                or not _KEY.fullmatch(item["key"]) or not isinstance(item.get("alias"), str)
                or not _KEY.fullmatch(item["alias"]) or type(item.get("read_only")) is not bool
                or item["key"] in keys or item["alias"] in aliases):
            raise MountUnavailableError("Invalid or duplicate mount identifier in catalogue")
        _source(item.get("source"))
        keys.add(item["key"])
        aliases.add(item["alias"])
    return data


def _unescape(value):
    return re.sub(r"\\(040|011|012|134)", lambda m: chr(int(m[1], 8)), value)


def _mounts():
    # Kernel state only: do not stat/read/write NAS contents or test connectivity.
    with _MOUNTINFO.open("rb") as stream:
        raw = stream.read(4 * 1024 * 1024 + 1)
    if len(raw) > 4 * 1024 * 1024:
        raise MountUnavailableError("Mount table is too large")
    out = []
    for line in raw.decode("utf-8").splitlines():
        before, after = line.split(" - ", 1)
        fields, extra = before.split(), after.split()
        if len(fields) < 6 or len(extra) < 3 or int(fields[0]) <= 0:
            raise ValueError("Malformed mount table")
        options = set(fields[5].split(",")) | set(extra[2].split(","))
        out.append({"target": _unescape(fields[4]), "source": _unescape(extra[1]),
                    "root": _unescape(fields[3]), "fs": extra[0], "ro": "ro" in options})
    return out


def _verify_mount(root, mapping, mounts, writable):
    roots = [m for m in mounts if m["target"] == str(root)]
    target = root / mapping["alias"]
    actual = [m for m in mounts if m["target"] == str(target)]
    if len(roots) != 1 or roots[0]["fs"] == "cifs" or not roots[0]["ro"]:
        raise MountUnavailableError("Mount management root is not a protected local mount")
    if len(actual) != 1 or actual[0]["fs"] != "cifs":
        raise MountUnavailableError("Share is not mounted in this container; refusing a local directory fallback")
    live = actual[0]
    source = live["source"]
    if live["root"] != "/":
        if not live["root"].startswith("/") or posixpath.normpath(live["root"]) != live["root"]:
            raise MountUnavailableError("Invalid mounted share subdirectory")
        source = source.rstrip("/") + live["root"]
    if _source(source) != _source(mapping["source"]) or live["ro"] != mapping["read_only"]:
        raise MountUnavailableError("Actual share or access mode differs from the platform mapping")
    if writable and live["ro"]:
        raise MountReadOnlyError("This share is mounted read-only")
    return target


def mount_path(key=None, *, source=None, writable=False):
    """Return pathlib.Path for a platform mount on the CURRENT execution host.

    Supply exactly one of a unique mount key or an exact SMB/UNC source. Reads
    the current mapping on every call; never creates a directory, contacts the
    NAS, supplies credentials, or falls back to a local path. ``writable=True``
    rejects a read-only mount but cannot promise NAS ACLs/connectivity or disk
    space. Real file I/O errors still propagate to the caller.
    """
    if (key is None) == (source is None) or type(writable) is not bool:
        raise ConfigurationError("Supply exactly one of key or source, and a boolean writable flag")
    if key is not None and (not isinstance(key, str) or not _KEY.fullmatch(key)):
        raise ConfigurationError("Invalid mount key; use the identifier from the Mounts page")
    try:
        wanted = _source(source) if source is not None else None
    except (ValueError, UnicodeError) as error:
        raise ConfigurationError("Invalid SMB source; use an exact UNC or //host/share path") from error
    if sys.platform != "linux":
        raise ConfigurationError("Mount lookup is available only inside a configured Linux platform task")
    root_value, runtime_value = os.getenv("CRAWLABLITE_MOUNT_ROOT"), os.getenv("CRAWLABLITE_MOUNT_RUNTIME")
    if not root_value or not runtime_value:
        raise ConfigurationError("Mount runtime is not configured on this execution node")
    try:
        import fcntl
        root, runtime = _directory(root_value), _directory(runtime_value)
        if runtime == root or root in runtime.parents:
            raise ConfigurationError("Mount coordination must not be stored on a network share")
        with _local_file(runtime / "usage.lock", 64) as usage:
            try:
                fcntl.flock(usage.fileno(), fcntl.LOCK_SH | fcntl.LOCK_NB)
            except BlockingIOError as error:
                raise MountUnavailableError("A mount change is in progress; check the Mounts page") from error
            with _local_file(runtime / "owner.lock", 64) as owner:
                try:
                    fcntl.flock(owner.fileno(), fcntl.LOCK_EX | fcntl.LOCK_NB)
                except OSError as error:
                    if error.errno not in (errno.EACCES, errno.EAGAIN):
                        raise
                else:
                    fcntl.flock(owner.fileno(), fcntl.LOCK_UN)
                    raise MountUnavailableError("Mount controller is not running; stale catalogue rejected")
                catalog = _catalog(runtime, root)
                found = [m for m in catalog["mounts"]
                         if m["key"] == key] if key is not None else [
                             m for m in catalog["mounts"] if _source(m["source"]) == wanted]
                if not found:
                    raise MountNotFoundError("Mount was not found on this execution host")
                if len(found) != 1:
                    raise AmbiguousMountError("More than one mount uses this source; specify its unique key")
                path = _verify_mount(root, found[0], _mounts(), writable)
                # An owner restart can coexist with a shared usage lease. Do not
                # return a mapping read across two different controller sessions.
                if _catalog(runtime, root)["session"] != catalog["session"]:
                    raise MountUnavailableError("Mount controller restarted during lookup; retry explicitly")
                return path
    except (ConfigurationError, MountError):
        raise
    except (OSError, ValueError, TypeError, KeyError, UnicodeError) as error:
        raise MountUnavailableError("Mount lookup failed; check this node's Mounts configuration") from error
