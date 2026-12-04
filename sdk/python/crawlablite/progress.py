"""Optional v1 progress telemetry; independent of result saving and third-party HTTP clients."""
from __future__ import annotations

import atexit
from dataclasses import dataclass, field
import json
import math
import os
import re
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
import warnings

_MAX_INTEGER = 9007199254740991
_PHASE = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}\Z")
_UNSET = object()


@dataclass(frozen=True)
class ProgressConfig:
    url: str
    token: str = field(repr=False)
    schema_version: int = 1

    def __post_init__(self):
        try:
            url = urllib.parse.urlsplit(self.url)
            valid = (url.scheme in ("http", "https") and url.hostname and url.port != 0
                     and not url.username and not url.password and not url.query and not url.fragment
                     and re.fullmatch(r"(?:/[^/?#]+)*/task-progress/[0-9a-f]{24}", url.path)
                     and not any(ord(c) <= 32 or ord(c) == 127 for c in self.url))
        except (ValueError, TypeError, AttributeError):
            valid = False
        if (not valid or not isinstance(self.token, str)
                or re.fullmatch(r"[0-9a-f]{64}", self.token) is None
                or type(self.schema_version) is not int or self.schema_version != 1):
            raise ValueError("invalid task progress configuration")

    @classmethod
    def from_env(cls):
        url = os.environ.get("CRAWLABLITE_PROGRESS_URL", "")
        token = os.environ.get("CRAWLABLITE_PROGRESS_TOKEN", "")
        version = os.environ.get("CRAWLABLITE_PROGRESS_SCHEMA_VERSION", "")
        if not url and not token and not version:
            return None
        if version != "1":
            raise ValueError("unsupported task progress protocol")
        return cls(url, token)


def _count(value, name):
    if type(value) is not int or value < 0 or value > _MAX_INTEGER:
        raise ValueError(name + " must be a nonnegative JSON-safe integer")


def _encode(snapshot):
    for key in ("completed", "failed", "skipped"):
        _count(snapshot.get(key, 0), key)
    _count(snapshot["sequence"], "sequence")
    if snapshot["sequence"] == 0:
        raise ValueError("progress sequence exhausted")
    total = snapshot["total"]
    if total is not None:
        _count(total, "total")
        if total < snapshot["completed"]:
            raise ValueError("total must be at least completed")
    if snapshot.get("failed", 0) + snapshot.get("skipped", 0) > snapshot["completed"]:
        raise ValueError("failed + skipped must not exceed completed")
    if not isinstance(snapshot["phase"], str) or _PHASE.fullmatch(snapshot["phase"]) is None:
        raise ValueError("invalid progress phase")
    unit = snapshot["unit"]
    if (not isinstance(unit, str) or not 1 <= len(unit) <= 32 or unit.strip() != unit
            or "\r" in unit or "\n" in unit):
        raise ValueError("invalid progress unit")
    for key, minimum, maximum in (("phase_label", 1, 64), ("message", 0, 160)):
        if key in snapshot and (not isinstance(snapshot[key], str) or not minimum <= len(snapshot[key]) <= maximum):
            raise ValueError("invalid progress " + key)
    try:
        raw = json.dumps(snapshot, ensure_ascii=False, allow_nan=False, separators=(",", ":")).encode("utf-8")
    except (UnicodeError, ValueError, TypeError):
        raise ValueError("invalid progress snapshot") from None
    if len(raw) > 4096:
        raise ValueError("progress snapshot exceeds 4096 bytes")
    return raw


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


class Progress:
    """One thread-safe reporter per execution; report() queues absolute snapshots.

    Calls never wait for HTTP. flush()/close() are explicitly bounded. Transmission
    failures disable telemetry after three attempts, not the crawler. Invalid local
    counters raise ValueError. Use the parent coordinator for multiprocessing.
    """

    def __init__(self, config: ProgressConfig | None = None, *, enabled: bool = True,
                 interval: float = 2.0, timeout: float = 1.0):
        if not math.isfinite(interval) or not 2 <= interval <= 10:
            raise ValueError("progress interval must be between 2 and 10 seconds")
        if not math.isfinite(timeout) or not 0 < timeout <= 2:
            raise ValueError("progress request timeout must be between 0 and 2 seconds")
        if config is not None and not isinstance(config, ProgressConfig):
            raise ValueError("config must be a ProgressConfig")
        self._pid = os.getpid()
        self._cv = threading.Condition()
        # Small scheduling margin avoids arriving just before the server's exact
        # two-second boundary when response/network latency changes between calls.
        self._interval, self._timeout = float(interval) + 0.05, float(timeout)
        self._heartbeat_seconds = 10.0
        self._snapshot = None
        self._sequence = self._acked = 0
        self._closed_phases = set()
        self._thread = None
        self._closing = self._closed = False
        self._deadline = float("inf")
        self._warned = set()
        self._status = "disabled"
        self._config = None
        if enabled:
            try:
                self._config = config if config is not None else ProgressConfig.from_env()
            except ValueError:
                self._warn("Progress disabled: invalid runner configuration.")
            if self._config is not None:
                self._status = "pending"
            else:
                self._warn("Progress disabled: no supported execution capability; crawler continues normally.")

    def _warn(self, message):
        # Even an application's warnings-as-errors setting must not turn optional
        # transport failures into business failures. No URL/token/body is included.
        if message not in self._warned:
            self._warned.add(message)
            try:
                warnings.warn(message, RuntimeWarning, stacklevel=3)
            except Exception:
                pass

    def _owner(self):
        if os.getpid() == self._pid:
            return True
        self._warn("Progress disabled in forked child; aggregate counters in the parent process.")
        return False

    @property
    def status(self):
        """disabled/pending/active/unavailable/closed; pending is not negotiation success."""
        if not self._owner():
            return "disabled"
        with self._cv:
            return self._status

    @property
    def last_acknowledged_sequence(self):
        if not self._owner():
            return 0
        with self._cv:
            return self._acked

    def report(self, *, completed: int, total: int | None, phase: str = "main",
               unit: str = "item", failed: int = 0, skipped: int = 0,
               phase_label: str | None = None, message: str | None = None) -> bool:
        """Queue a full snapshot (True means queued, NOT acknowledged by the server)."""
        if not self._owner():
            return False
        with self._cv:
            return self._report_locked(completed=completed, total=total, phase=phase, unit=unit,
                                       failed=failed, skipped=skipped, phase_label=phase_label, message=message)

    def _report_locked(self, **values):
        snapshot = {"schema_version": 1, "sequence": self._sequence + 1,
                    **{key: value for key, value in values.items() if value is not None or key == "total"}}
        _encode(snapshot)  # A programmer error is not a network error, even when disabled.
        previous = self._snapshot
        changing = previous is not None and snapshot["phase"] != previous["phase"]
        if changing:
            if snapshot["phase"] in self._closed_phases or len(self._closed_phases) >= 63:
                raise ValueError("closed phase cannot be reopened, or 64-phase limit exceeded")
        elif previous is not None:
            if (snapshot["unit"] != previous["unit"]
                    or any(snapshot[key] < previous[key] for key in ("completed", "failed", "skipped"))):
                raise ValueError("unit must stay fixed and settled counts must not decrease within a phase")
        if self._closing or self._closed or self._status in ("disabled", "unavailable"):
            return False
        if changing:
            self._closed_phases.add(previous["phase"])
        self._sequence = snapshot["sequence"]
        self._snapshot = snapshot  # Single slot: no history/queue growth for large crawls.
        if self._thread is None:
            self._thread = threading.Thread(target=self._run, name="crawlablite-progress", daemon=True)
            self._thread.start()
        self._cv.notify_all()
        return True

    def start_phase(self, phase: str, *, total: int | None, unit: str = "item",
                    phase_label: str | None = None, message: str | None = None) -> bool:
        return self.report(completed=0, total=total, phase=phase, unit=unit,
                           phase_label=phase_label, message=message)

    def advance(self, count: int = 1, *, failed: int = 0, skipped: int = 0, message=_UNSET) -> bool:
        """Local increments only; every HTTP request remains an absolute snapshot."""
        _count(count, "count")
        _count(failed, "failed")
        _count(skipped, "skipped")
        if failed + skipped > count:
            raise ValueError("failed + skipped must not exceed count")
        if not self._owner():
            return False
        with self._cv:
            if self._snapshot is None:
                if self._status in ("disabled", "unavailable"):
                    return False
                raise ValueError("start a phase or report an initial snapshot before advance")
            s = self._snapshot
            return self._report_locked(completed=s["completed"] + count, total=s["total"], phase=s["phase"],
                                       unit=s["unit"], failed=s["failed"] + failed, skipped=s["skipped"] + skipped,
                                       phase_label=s.get("phase_label"),
                                       message=s.get("message") if message is _UNSET else message)

    def flush(self, timeout: float = 3.5) -> bool:
        if not math.isfinite(timeout) or timeout < 0 or timeout > 10:
            raise ValueError("flush timeout must be between 0 and 10 seconds")
        if not self._owner():
            return False
        deadline = time.monotonic() + timeout
        with self._cv:
            target = self._sequence
            if self._snapshot is None:
                return False
            self._cv.notify_all()
            while self._acked < target and self._status not in ("disabled", "unavailable", "closed"):
                remaining = deadline - time.monotonic()
                if remaining <= 0:
                    return False
                self._cv.wait(remaining)
            return self._acked >= target

    def close(self, timeout: float = 3.5) -> bool:
        if not math.isfinite(timeout) or timeout < 0 or timeout > 10:
            raise ValueError("close timeout must be between 0 and 10 seconds")
        if not self._owner():
            return False
        deadline = time.monotonic() + timeout
        with self._cv:
            self._closing = True
            self._deadline = min(self._deadline, deadline)
            self._cv.notify_all()
            thread = self._thread
            target = self._sequence
        if thread is not None and thread is not threading.current_thread():
            thread.join(max(0, deadline - time.monotonic()))
        with self._cv:
            self._closed = True
            self._status = "closed"
            return self._snapshot is not None and self._acked >= target

    def __enter__(self):
        return self

    def __exit__(self, exc_type, exc_value, traceback):
        self.close()
        return False

    def _request(self, method, payload=None):
        request = urllib.request.Request(self._config.url, data=payload, method=method,
                                         headers={"Authorization": "Bearer " + self._config.token,
                                                  "Content-Type": "application/json"})
        # No process-wide opener, environment proxy, redirects or additional dependency.
        opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), _NoRedirect())
        try:
            deadline = time.monotonic() + self._timeout
            with opener.open(request, timeout=self._timeout) as response:
                raw = bytearray()
                while len(raw) <= 16384:
                    if time.monotonic() >= deadline:
                        return 0, None
                    # read1 performs at most one underlying read, so a peer that
                    # trickles bytes cannot extend read() indefinitely.
                    chunk = response.read1(16385 - len(raw))
                    if not chunk:
                        break
                    raw.extend(chunk)
                if len(raw) > 16384:
                    return 0, None
                return response.status, json.loads(raw)
        except urllib.error.HTTPError as error:
            code = error.code
            error.close()
            return code, None
        except Exception:
            return 0, None

    def _unavailable(self):
        with self._cv:
            self._status = "unavailable"
            self._cv.notify_all()
        self._warn("Progress unavailable: telemetry stopped; crawler execution and result saving are unchanged.")

    def _run(self):
        try:
            negotiated = False
            for _ in range(2):
                with self._cv:
                    if self._closed or (self._closing and time.monotonic() >= self._deadline):
                        return
                code, packet = self._request("GET")
                if code == 200 and isinstance(packet, dict):
                    data = packet.get("data", {})
                    versions = data.get("schema_versions") if isinstance(data, dict) else None
                    negotiated = (isinstance(data, dict) and isinstance(versions, list)
                                  and all(type(v) is int for v in versions) and 1 in versions
                                  and data.get("max_snapshot_bytes") == 4096 and data.get("min_interval_seconds") == 2)
                    break
                if code not in (0, 429, 500, 502, 503, 504) or self._closing:
                    break
            if not negotiated:
                self._unavailable()
                return
            with self._cv:
                if self._closed:
                    return
                self._status = "active"
                self._cv.notify_all()
            last_attempt = last_success = float("-inf")
            failures = 0
            while True:
                with self._cv:
                    now = time.monotonic()
                    if self._closed or (self._closing and (now >= self._deadline or self._acked >= self._sequence)):
                        break
                    pending = self._snapshot is not None and self._sequence > self._acked
                    due = last_attempt + self._interval if pending else last_success + self._heartbeat_seconds
                    if now < due:
                        self._cv.wait(min(due - now, max(0, self._deadline - now)))
                        continue
                    if not pending:
                        self._sequence += 1
                        self._snapshot = {**self._snapshot, "sequence": self._sequence}
                    candidate = self._snapshot.copy()
                    payload = _encode(candidate)
                last_attempt = time.monotonic()
                code, packet = self._request("POST", payload)
                data = packet.get("data", {}) if isinstance(packet, dict) else {}
                if (code == 200 and isinstance(data, dict) and type(data.get("sequence")) is int
                        and data["sequence"] == candidate["sequence"] and type(data.get("accepted")) is bool):
                    with self._cv:
                        self._acked = candidate["sequence"]
                        self._cv.notify_all()
                    last_success, failures = time.monotonic(), 0
                else:
                    failures += 1
                    if code not in (0, 429, 500, 502, 503, 504) or failures >= 3:
                        self._unavailable()
                        return
        except Exception:
            # Protect only the telemetry worker, never the caller's business code.
            self._unavailable()
        finally:
            with self._cv:
                if self._closing:
                    self._closed, self._status = True, "closed"
                self._cv.notify_all()


_default = None
_default_lock = threading.Lock()
_default_pid = os.getpid()


def report_progress(*, completed: int, total: int | None, phase: str = "main", unit: str = "item",
                    failed: int = 0, skipped: int = 0, phase_label: str | None = None,
                    message: str | None = None) -> bool:
    """Lazy single-process absolute reporter. Do not mix with another Progress instance."""
    global _default
    if os.getpid() != _default_pid:
        return False  # Avoid an inherited locked mutex and a second fork reporter.
    with _default_lock:
        if _default is None:
            _default = Progress()
        reporter = _default
    return reporter.report(completed=completed, total=total, phase=phase, unit=unit,
                           failed=failed, skipped=skipped, phase_label=phase_label, message=message)


def flush_progress(timeout: float = 3.5) -> bool:
    if os.getpid() != _default_pid or _default is None:
        return False
    return _default.flush(timeout)


def _close_default():
    if os.getpid() == _default_pid and _default is not None:
        _default.close(timeout=1.0)


atexit.register(_close_default)
