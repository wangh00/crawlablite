import hashlib
import importlib.util
import json
import os
from pathlib import Path
import time
import unittest
from concurrent.futures import ThreadPoolExecutor
from unittest.mock import patch

import grpc
from crawlablite import Client, TaskConfig, ConfigurationError, InvalidItemError, SaveError, CrawlablitePipeline
from crawlablite._protocol.entity import response_pb2, response_code_pb2
from crawlablite._protocol.services import task_service_pb2_grpc

TID = "112233445566778899aabbcc"


class MasterFixture(task_service_pb2_grpc.TaskServiceServicer):
    def __init__(self):
        self.calls = []
        self.mode = "ok"

    def Subscribe(self, requests, context):
        if dict(context.invocation_metadata()).get("authorization") != "fixture-key":
            context.abort(grpc.StatusCode.UNAUTHENTICATED, "invalid key")
        messages = list(requests)
        records = []
        for msg in messages:
            if msg.code != 3:
                context.abort(grpc.StatusCode.INVALID_ARGUMENT, "invalid code")
            data = json.loads(msg.data)
            self.calls.append(data)
            records.extend(data["data"])
        if self.mode == "timeout":
            time.sleep(0.2)
        if self.mode == "reject" or (self.mode == "second-fails" and len(self.calls) == 2):
            context.abort(grpc.StatusCode.FAILED_PRECONDITION, "fixture write failure")
        return response_pb2.Response(code=response_code_pb2.ERROR if self.mode == "error" else response_code_pb2.OK,
                                     message="success" if self.mode == "old" else "saved",
                                     total=999 if self.mode == "count" else len(records),
                                     error="fixture rejection" if self.mode == "error" else "")


class SDKTests(unittest.TestCase):
    def setUp(self):
        self.fixture = MasterFixture()
        self.server = grpc.server(ThreadPoolExecutor(max_workers=2))
        task_service_pb2_grpc.add_TaskServiceServicer_to_server(self.fixture, self.server)
        port = self.server.add_insecure_port("127.0.0.1:0")
        self.server.start()
        self.config = TaskConfig(TID, "127.0.0.1:%d" % port, "fixture-key")
        self.client = Client(self.config)

    def tearDown(self):
        self.client.close()
        self.server.stop(0).wait()

    def test_single_item_is_acknowledged_and_does_not_mutate_input(self):
        item = {"title": "中文", "_tid": "spoof", "nested": {"ok": True}}
        self.assertEqual(self.client.save_item(item), 1)
        self.assertEqual(item["_tid"], "spoof")
        data = self.fixture.calls[0]
        self.assertEqual(data["task_id"], TID)
        self.assertEqual(data["data"][0]["_tid"], TID)

    def test_batches_and_generator(self):
        self.assertEqual(self.client.save_items(({"n": i} for i in range(5)), batch_size=2), 5)
        self.assertEqual([len(c["data"]) for c in self.fixture.calls], [2, 2, 1])

    def test_empty_items_do_not_open_rpc(self):
        self.assertEqual(self.client.save_items([]), 0)
        self.assertEqual(self.fixture.calls, [])

    def test_bad_inputs_fail_before_rpc(self):
        for item in (None, {"_id": "reserved"}, {"value": float("nan")}, {"value": b"bytes"}, {"a.b": 1}, {"$bad": 1}):
            with self.subTest(item=repr(item)), self.assertRaises(InvalidItemError):
                self.client.save_item(item)
        self.assertEqual(self.fixture.calls, [])
        for size in (0, -1, 1001, True, 1.5):
            with self.assertRaises(InvalidItemError):
                self.client.save_items([], batch_size=size)
        with self.assertRaises(InvalidItemError):
            self.client.save_items({"not": "a sequence"})

    def test_large_integer_does_not_silently_lose_precision(self):
        for number in (2 ** 53, -(2 ** 53), 1234567890123456789):
            with self.assertRaises(InvalidItemError):
                self.client.save_item({"nested": [{"identifier": number}]})
        self.assertEqual(self.fixture.calls, [])
        self.assertEqual(self.client.save_item({"identifier": "1234567890123456789"}), 1)
        self.assertEqual(self.client.save_item({"number": 9007199254740991}), 1)

    def test_oversize_batch_does_not_open_rpc(self):
        with self.assertRaises(InvalidItemError):
            self.client.save_item({"text": "x" * (3 * 1024 * 1024)})
        self.assertEqual(self.fixture.calls, [])

    def test_write_failure_is_visible_without_retry(self):
        self.fixture.mode = "reject"
        with self.assertRaises(SaveError):
            self.client.save_item({"title": "fixture"})
        self.assertEqual(len(self.fixture.calls), 1)

    def test_partial_call_reports_confirmed_count(self):
        self.fixture.mode = "second-fails"
        with self.assertRaises(SaveError) as error:
            self.client.save_items([{"n": i} for i in range(3)], batch_size=1)
        self.assertEqual(error.exception.confirmed_count, 1)
        self.assertEqual(len(self.fixture.calls), 2)

    def test_wrong_key_is_not_success(self):
        with Client(TaskConfig(TID, self.config.address, "wrong-key")) as client:
            with self.assertRaises(SaveError):
                client.save_item({"title": "fixture"})
        self.assertEqual(self.fixture.calls, [])

    def test_old_error_and_wrong_count_ack_are_rejected(self):
        for mode in ("old", "error", "count"):
            self.fixture.mode = mode
            with self.subTest(mode=mode), self.assertRaises(SaveError):
                self.client.save_item({"title": "fixture"})

    def test_timeout_is_visible(self):
        self.fixture.mode = "timeout"
        with Client(self.config, timeout=0.03) as client:
            with self.assertRaises(SaveError):
                client.save_item({"title": "fixture"})

    def test_missing_config_and_legacy_only_env_fail(self):
        with patch.dict(os.environ, {"CRAWLAB_TASK_ID": TID, "CRAWLAB_GRPC_ADDRESS": self.config.address,
                                     "CRAWLAB_GRPC_AUTH_KEY": "fixture-key"}, clear=True):
            with self.assertRaises(ConfigurationError):
                TaskConfig.from_env()
        for task_id in ("", "bad", "0" * 24):
            with self.assertRaises(ConfigurationError):
                TaskConfig(task_id, self.config.address, "fixture-key")
        self.assertNotIn("fixture-key", repr(self.config))

    def test_scrapy_adapter_preserves_item(self):
        item = {"title": "fixture"}
        with patch("crawlablite.pipelines.save_item") as save:
            self.assertIs(CrawlablitePipeline().process_item(item, object()), item)
            save.assert_called_once_with(item)

    def test_generated_protocol_matches_repository(self):
        root = Path(__file__).resolve().parents[3]
        manifest = json.loads((root / "sdk/python/proto/schema-manifest.json").read_text())
        for rel, expected in manifest.items():
            self.assertEqual(hashlib.sha256((root / "grpc/proto" / rel).read_bytes()).hexdigest(), expected)
        self.assertEqual(list(task_service_pb2_grpc.TaskServiceStub(self.client._channel).Subscribe._method.decode().split("/"))[-2:],
                         ["grpc.TaskService", "Subscribe"])


if __name__ == "__main__":
    unittest.main()
