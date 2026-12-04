import json
import unittest
from concurrent.futures import ThreadPoolExecutor
from unittest.mock import patch
import grpc
from crawlablite import Client, TaskConfig, InvalidItemError, SaveError, MySQLSaveResult, save_items_mysql
from crawlablite._protocol.entity import response_pb2, response_code_pb2
from crawlablite._protocol.services import task_service_pb2_grpc
from test_sdk import TID

class MySQLFixture(task_service_pb2_grpc.TaskServiceServicer):
    def __init__(self):
        self.calls = []
        self.mode = "ok"
    def Subscribe(self, requests, context):
        msgs = list(requests)
        self.calls.extend(json.loads(m.data) for m in msgs)
        msg = msgs[0]
        n = len(self.calls[-1]["data"])
        if msg.code == 3:
            return response_pb2.Response(code=0, message="saved", total=n)
        if msg.code != 13 or self.mode == "old-server":
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "unsupported code")
        if self.mode == "second-fails" and len(self.calls) == 2:
            context.abort(grpc.StatusCode.FAILED_PRECONDITION, "write failed")
        skipped = 1 if self.mode == "skip" else 0
        counts = dict(version=1, submitted=n, inserted=n-skipped, skipped=skipped)
        if self.mode == "bad-count": counts["inserted"] = n+1
        return response_pb2.Response(code=0, message="saved_mysql", total=n-skipped,
                                     data=b"not-json" if self.mode == "bad-json" else json.dumps(counts).encode())

class MySQLTests(unittest.TestCase):
    def setUp(self):
        self.fixture = MySQLFixture()
        self.server = grpc.server(ThreadPoolExecutor(max_workers=2))
        task_service_pb2_grpc.add_TaskServiceServicer_to_server(self.fixture, self.server)
        port = self.server.add_insecure_port("127.0.0.1:0")
        self.server.start()
        self.client = Client(TaskConfig(TID, "127.0.0.1:%d" % port, "fixture-key"))
    def tearDown(self):
        self.client.close()
        self.server.stop(0).wait()
    def test_public_function_and_client(self):
        with patch("crawlablite.mysql._get_client", return_value=self.client):
            result = save_items_mysql([{"product_id":"a", "price":2}], unique_by="product_id",
                                      index_fields=["price"], field_types={"price":"number"})
        self.assertEqual(result, MySQLSaveResult(1,1,0,1))
        self.assertEqual(self.fixture.calls[0]["mysql_options"]["unique_by"], ["product_id"])
    def test_aliases_generator_batches_and_input_unchanged(self):
        item = {"sku":"x", "_tid":"spoof"}
        result = self.client.save_items_mysql((dict(item) for _ in range(3)), batch_size=2,
                                              unique_id="sku", index_field="sku")
        self.assertEqual(result, MySQLSaveResult(3,3,0,2))
        self.assertEqual(item["_tid"], "spoof")
        self.assertEqual(self.fixture.calls[0]["data"][0]["_tid"], TID)
    def test_legacy_save_items_has_no_options_and_keeps_integer_return(self):
        self.assertEqual(self.client.save_items([{"value":None}]), 1)
        self.assertNotIn("mysql_options", self.fixture.calls[0])
    def test_empty_and_invalid_options_do_not_send(self):
        self.assertEqual(self.client.save_items_mysql([]), MySQLSaveResult())
        for opts in ({"unique_scope":"table"},{"on_conflict":"update"},{"on_conflict":"skip"},
                     {"unique_by":["x","x"]},{"unique_by":"_tid"}, {"index_field":"x.y"},
                     {"unique_by":"x","unique_id":"y"},{"field_types":{"price":"number"}}):
            with self.subTest(opts=opts),self.assertRaises(InvalidItemError):
                self.client.save_items_mysql([],**opts)
        self.assertEqual(self.fixture.calls,[])
    def test_unique_values_and_index_types_are_validated(self):
        for item in ({}, {"sku":None},{"sku":""},{"sku":True},{"sku":1}):
            with self.assertRaises(InvalidItemError):self.client.save_items_mysql([item],unique_by="sku")
        with self.assertRaises(InvalidItemError):
            self.client.save_items_mysql([{"title":"x"*192}],index_fields="title")
        with self.assertRaises(InvalidItemError):
            self.client.save_items_mysql([{"price":True}],index_fields="price",field_types={"price":"number"})
        self.assertEqual(self.fixture.calls,[])
    def test_byte_splitting_is_mysql_only(self):
        items=[{"text":"中文"*180} for _ in range(3)]
        with patch("crawlablite.mysql.MAX_MESSAGE_BYTES",1500):
            result=self.client.save_items_mysql(items)
        self.assertEqual(result.inserted,3)
        self.assertEqual([len(c["data"]) for c in self.fixture.calls],[1,1,1])
    def test_single_oversize_fails_before_rpc(self):
        with patch("crawlablite.mysql.MAX_MESSAGE_BYTES",250):
            with self.assertRaises(InvalidItemError):self.client.save_items_mysql([{"text":"x"*300}])
        self.assertEqual(self.fixture.calls,[])
    def test_skip_counts_not_input_length(self):
        self.fixture.mode="skip"
        result=self.client.save_items_mysql([{"sku":"a"},{"sku":"a"}],unique_by="sku",on_conflict="skip")
        self.assertEqual(result,MySQLSaveResult(2,1,1,1))
    def test_old_server_and_bad_ack_do_not_fallback(self):
        for mode in ("old-server","bad-count","bad-json"):
            self.fixture.mode=mode
            with self.assertRaises(SaveError):self.client.save_items_mysql([{"sku":"a"}])
        self.assertEqual(len(self.fixture.calls),3)
    def test_partial_failure_exposes_inserted_and_skipped(self):
        self.fixture.mode="second-fails"
        with self.assertRaises(SaveError) as e:
            self.client.save_items_mysql([{"n":1},{"n":2}],batch_size=1)
        self.assertEqual((e.exception.confirmed_count,e.exception.confirmed_inserted,e.exception.confirmed_skipped),(1,1,0))
        self.assertEqual(len(self.fixture.calls),2)

if __name__=="__main__":unittest.main()
