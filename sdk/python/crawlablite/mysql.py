"""MySQL-only acknowledged writes; legacy save_items is intentionally unchanged."""
import json
import math
import re
from collections.abc import Mapping
from dataclasses import dataclass
import grpc
from .client import MAX_MESSAGE_BYTES, _validate_json, _get_client
from .errors import InvalidItemError, SaveError
from ._protocol.entity import response_code_pb2, stream_message_code_pb2, stream_message_pb2


@dataclass(frozen=True)
class MySQLSaveResult:
    submitted: int = 0
    inserted: int = 0
    skipped: int = 0
    batches: int = 0


def _fields(value, name):
    if value is None:
        return []
    if isinstance(value, str):
        value = [value]
    if not isinstance(value, (list, tuple)) or len(value) > 8:
        raise InvalidItemError(name + " must contain at most eight flat field names")
    fields = list(value)
    if any(not isinstance(k, str) or not re.fullmatch(r"[A-Za-z][A-Za-z0-9_]{0,62}", k)
           or k in ("data", "created_ts") for k in fields) or len(set(fields)) != len(fields):
        raise InvalidItemError(name + " requires distinct ASCII business field names (no reserved fields)")
    return fields


def _options(unique_by, unique_scope, index_fields, on_conflict, field_types, unique_id, index_field):
    if unique_id is not None:
        if unique_by is not None:
            raise InvalidItemError("Use unique_by or unique_id, not both")
        unique_by = unique_id
    if index_field is not None:
        if index_fields is not None:
            raise InvalidItemError("Use index_fields or index_field, not both")
        index_fields = index_field
    unique = _fields(unique_by, "unique_by")
    indexes = sorted(_fields(index_fields, "index_fields"))
    if unique_scope != "task":
        raise InvalidItemError("Only task-scoped uniqueness is supported; table-wide overwrite is not enabled")
    if on_conflict not in ("error", "skip") or (on_conflict == "skip" and not unique):
        raise InvalidItemError("on_conflict must be error, or skip with unique_by")
    used = set(unique + indexes)
    if len(used) > 8 or (field_types is not None and not isinstance(field_types, Mapping)):
        raise InvalidItemError("At most eight configured fields; field_types must be a dictionary")
    types = dict(field_types or {})
    if any(k not in used or v not in ("string", "number") for k, v in types.items()):
        raise InvalidItemError("field_types only accepts configured fields with string/number types")
    types = {k: types.get(k, "string") for k in sorted(used)}
    return dict(unique_by=unique, unique_scope="task", index_fields=indexes,
                on_conflict=on_conflict, field_types=types)


def _record(item, task_id, opts):
    if not isinstance(item, Mapping) or "_id" in item:
        raise InvalidItemError("Each result must be a dictionary without the reserved _id")
    try:
        _validate_json(item)
    except RecursionError as exc:
        raise InvalidItemError("Item values must not contain cycles or excessive nesting") from exc
    for key, typ in opts["field_types"].items():
        value = item.get(key)
        if value is None:
            if key in opts["unique_by"]:
                raise InvalidItemError("Unique field is missing/null: " + key)
            continue
        if typ == "string":
            if not isinstance(value, str) or (key in opts["unique_by"] and not value):
                raise InvalidItemError("Configured string field is invalid: " + key)
            if key in opts["index_fields"] and len(value) > 191:
                raise InvalidItemError("Indexed strings must not exceed 191 characters: " + key)
        elif isinstance(value, bool) or not isinstance(value, (int, float)) or not math.isfinite(value) or abs(value) > 9007199254740991:
            raise InvalidItemError("Configured number field is invalid: " + key)
    record = dict(item)
    record["_tid"] = task_id
    return record


def _save_batch(client, records, opts):
    payload = json.dumps(dict(task_id=client.config.task_id.lower(), data=records, mysql_options=opts),
                         ensure_ascii=False, allow_nan=False, separators=(",", ":")).encode("utf-8")
    if len(payload) > MAX_MESSAGE_BYTES:
        raise InvalidItemError("Single MySQL batch exceeds 3 MiB")
    msg = stream_message_pb2.StreamMessage(code=stream_message_code_pb2.INSERT_DATA_MYSQL, data=payload)
    try:
        response = client._stub.Subscribe(iter((msg,)), timeout=client.timeout,
                                         metadata=(("authorization", client.config.auth_key),))
    except grpc.RpcError as exc:
        raise SaveError("MySQL save failed (%s): %s. Current batch may have committed; do not blindly retry."
                        % (exc.code().name, exc.details())) from exc
    try:
        counts = json.loads(response.data)
        valid = (response.code == response_code_pb2.OK and not response.error
                 and response.message == "saved_mysql" and counts.get("version") == 1
                 and all(type(counts.get(k)) is int and counts[k] >= 0 for k in ("submitted", "inserted", "skipped"))
                 and counts["submitted"] == len(records)
                 and counts["inserted"] + counts["skipped"] == len(records)
                 and response.total == counts["inserted"])
    except (ValueError, TypeError, AttributeError):
        valid = False
    if not valid:
        raise SaveError("Master did not acknowledge MySQL inserted/skipped counts; update the server")
    return MySQLSaveResult(counts["submitted"], counts["inserted"], counts["skipped"], 1)


def save_with_client(client, items, *, batch_size=100, unique_by=None, unique_scope="task",
                     index_fields=None, on_conflict="error", field_types=None,
                     unique_id=None, index_field=None):
    opts = _options(unique_by, unique_scope, index_fields, on_conflict, field_types, unique_id, index_field)
    if isinstance(batch_size, bool) or not isinstance(batch_size, int) or not 1 <= batch_size <= 1000:
        raise InvalidItemError("batch_size must be an integer between 1 and 1000")
    if isinstance(items, (Mapping, str, bytes)):
        raise InvalidItemError("save_items_mysql expects an iterable of dictionaries")
    try:
        items = iter(items)
    except TypeError as exc:
        raise InvalidItemError("save_items_mysql expects an iterable of dictionaries") from exc
    task_id = client.config.task_id.lower()
    overhead = len(json.dumps(dict(task_id=task_id, data=[], mysql_options=opts),
                              ensure_ascii=False, separators=(",", ":")).encode("utf-8"))
    batch, size = [], overhead
    totals = MySQLSaveResult()
    def flush(records):
        nonlocal totals
        result = _save_batch(client, records, opts)
        totals = MySQLSaveResult(totals.submitted + result.submitted, totals.inserted + result.inserted,
                                totals.skipped + result.skipped, totals.batches + 1)
    try:
        for item in items:
            record = _record(item, task_id, opts)
            length = len(json.dumps(record, ensure_ascii=False, allow_nan=False,
                                    separators=(",", ":")).encode("utf-8"))
            if overhead + length > MAX_MESSAGE_BYTES:
                raise InvalidItemError("Single result exceeds 3 MiB; split large result data")
            if batch and (len(batch) == batch_size or size + 1 + length > MAX_MESSAGE_BYTES):
                flush(batch)
                batch, size = [], overhead
            size += length + (1 if batch else 0)
            batch.append(record)
        if batch:
            flush(batch)
    except (SaveError, InvalidItemError) as exc:
        exc.confirmed_count = totals.submitted
        exc.confirmed_inserted = totals.inserted
        exc.confirmed_skipped = totals.skipped
        raise
    return totals


def save_items_mysql(items, **options):
    return save_with_client(_get_client(), items, **options)
