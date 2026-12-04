from crawlablite import save_item, save_items

print("Saving SDK demo results", flush=True)
assert save_item({"title": "SDK 单条测试", "value": 1}) == 1
assert save_items([{"title": "SDK 批量测试", "value": i} for i in range(2, 5)]) == 3
print("Master acknowledged 4 results", flush=True)
