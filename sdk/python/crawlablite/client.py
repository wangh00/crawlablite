"""Synchronous, acknowledged task results. No direct database access or retries."""
import json
import math
import os
import re
import threading
from collections.abc import Mapping
from dataclasses import dataclass, field

import grpc

from ._protocol.entity import response_code_pb2, stream_message_code_pb2, stream_message_pb2
from ._protocol.services.task_service_pb2_grpc import TaskServiceStub
from .errors import ConfigurationError, InvalidItemError, SaveError

MAX_MESSAGE_BYTES = 3 * 1024 * 1024  # Leave room below the server's 4 MiB gRPC limit.


@dataclass(frozen=True)
class TaskConfig:
    task_id: str
    address: str
    auth_key: str = field(repr=False)

    def __post_init__(self):
        if not re.fullmatch(r"[0-9a-fA-F]{24}", self.task_id or "") or self.task_id == "0" * 24:
            raise ConfigurationError("CRAWLABLITE_TASK_ID must be a nonzero 24-digit ObjectID")
        if not self.address or any(c.isspace() for c in self.address):
            raise ConfigurationError("CRAWLABLITE_GRPC_ADDRESS is required (host:port)")
        if not self.auth_key:
            raise ConfigurationError("CRAWLABLITE_GRPC_AUTH_KEY is required")

    @classmethod
    def from_env(cls):
        return cls(*(os.environ.get("CRAWLABLITE_" + key, "")
                     for key in ("TASK_ID", "GRPC_ADDRESS", "GRPC_AUTH_KEY")))


def _validate_json(value):
    if isinstance(value, Mapping):
        for key, child in value.items():
            if not isinstance(key, str) or not key or "\x00" in key or key.startswith("$") or "." in key:
                raise InvalidItemError("Item keys must be nonempty strings without NUL, '.' or a leading '$'")
            _validate_json(child)
    elif isinstance(value, (list, tuple)):
        for child in value:
            _validate_json(child)
    elif value is None or isinstance(value, (str, bool)):
        return
    elif isinstance(value, int):
        # Current Master JSON decoding and browser rendering use float64 numbers.
        if abs(value) > 9007199254740991:
            raise InvalidItemError("Integers outside the JSON safe range must be converted to strings")
        return
    elif isinstance(value, float) and math.isfinite(value):
        return
    else:
        raise InvalidItemError("Item values must be JSON-compatible; convert datetime/bytes/ObjectID explicitly")


class Client:
    def __init__(self, config=None, *, timeout=30):
        self.config = config or TaskConfig.from_env()
        if not isinstance(timeout, (int, float)) or not math.isfinite(timeout) or timeout <= 0:
            raise ConfigurationError("timeout must be a positive number of seconds")
        self.timeout = timeout
        # Shared node keys travel over plaintext gRPC. Use only a trusted network.
        self._channel = grpc.insecure_channel(self.config.address, options=(("grpc.enable_retries", 0),))
        self._stub = TaskServiceStub(self._channel)

    def close(self):
        self._channel.close()

    def __enter__(self):
        return self

    def __exit__(self, *_):
        self.close()

    def save_item(self, *items):
        return self.save_items(items)

    def save_items(self, items, *, batch_size=100):
        if isinstance(items, (Mapping, str, bytes)):
            raise InvalidItemError("save_items expects an iterable of dictionaries, not a dictionary/string")
        if isinstance(batch_size, bool) or not isinstance(batch_size, int) or not 1 <= batch_size <= 1000:
            raise InvalidItemError("batch_size must be an integer between 1 and 1000")
        try:
            items = iter(items)
        except TypeError as exc:
            raise InvalidItemError("save_items expects an iterable of dictionaries") from exc
        saved = 0
        batch = []
        try:
            for item in items:
                if not isinstance(item, Mapping):
                    raise InvalidItemError("Each result item must be a dictionary")
                if "_id" in item:
                    raise InvalidItemError("_id is reserved for Master-generated MongoDB identifiers")
                try:
                    _validate_json(item)
                except RecursionError as exc:
                    raise InvalidItemError("Item values must not contain cycles or excessively deep nesting") from exc
                record = dict(item)  # Never mutate the caller's dictionary.
                record["_tid"] = self.config.task_id.lower()
                batch.append(record)
                if len(batch) == batch_size:
                    saved += self._save_batch(batch)
                    batch = []
            if batch:
                saved += self._save_batch(batch)
        except (SaveError, InvalidItemError) as exc:
            exc.confirmed_count = getattr(exc, "confirmed_count", 0) + saved
            raise
        return saved

    def save_items_mysql(self, items, **options):
        from .mysql import save_with_client
        return save_with_client(self, items, **options)

    def _save_batch(self, records):
        try:
            data = json.dumps({"task_id": self.config.task_id.lower(), "data": records},
                              ensure_ascii=False, allow_nan=False, separators=(",", ":")).encode("utf-8")
        except (TypeError, ValueError, RecursionError) as exc:
            raise InvalidItemError("Result items could not be encoded as JSON") from exc
        if len(data) > MAX_MESSAGE_BYTES:
            raise InvalidItemError("Batch exceeds 3 MiB; reduce batch_size or item size")
        message = stream_message_pb2.StreamMessage(code=stream_message_code_pb2.INSERT_DATA, data=data)
        try:
            response = self._stub.Subscribe(iter((message,)), timeout=self.timeout,
                                            metadata=(("authorization", self.config.auth_key),))
        except grpc.RpcError as exc:
            raise SaveError("Master save failed (%s): %s. Current batch may have been written; do not blindly retry."
                            % (exc.code().name, exc.details())) from exc
        if response.code != response_code_pb2.OK or response.error:
            raise SaveError("Master rejected result batch: " + (response.error or response.message))
        if response.message != "saved" or response.total != len(records):
            raise SaveError("Master did not acknowledge the exact saved count; update the server before using this SDK")
        return response.total


_default_client = None
_default_lock = threading.Lock()


def _get_client():
    global _default_client
    with _default_lock:
        if _default_client is None:
            _default_client = Client()
        return _default_client


def save_item(*items):
    return _get_client().save_item(*items)


def save_items(items, *, batch_size=100):
    return _get_client().save_items(items, batch_size=batch_size)
