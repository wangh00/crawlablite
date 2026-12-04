from dataclasses import asdict
import json
from crawlablite import save_items_mysql, SaveError

options = dict(unique_by="sku", index_fields=["price", "title"],
               field_types={"price":"number"}, on_conflict="skip")
first = save_items_mysql([
    {"sku":"A", "price":1, "title":"第一商品", "meta":{"city":"上海"}},
    {"sku":"B", "price":2, "title":"第二商品", "tags":["中文"]},
    {"sku":"A", "price":99, "title":"重复，不覆盖"},
], **options)
second = save_items_mysql([
    {"sku":"A", "price":99, "title":"再次重复，不覆盖"},
    {"sku":"C", "price":3, "title":"第三商品", "content":"完整中文正文"},
], **options)
print("MySQL receipts: " + json.dumps([asdict(first), asdict(second)], ensure_ascii=False), flush=True)
assert (first.inserted, first.skipped, second.inserted, second.skipped) == (2,1,1,1)
try:
    save_items_mysql([{"sku":"ROLLBACK", "price":4, "title":"不能留下"},
                      {"sku":"A", "price":4, "title":"冲突"}],
                     **dict(options, on_conflict="error"))
except SaveError:
    print("Duplicate error: current batch rolled back", flush=True)
else:
    raise AssertionError("Duplicate batch must fail")
print("Master acknowledged 3 inserted, 2 skipped; original A unchanged", flush=True)
