from crawlablite import save_item, save_items
print("Saving MySQL SDK demo results", flush=True)
count = save_item({"title":"中文 MySQL 单条", "value":1, "enabled":True, "price":12.5, "meta":{"city":"上海"}, "tags":["demo","mysql"]})
count += save_items([
 {"title":"MySQL 批量测试", "value":2, "enabled":False, "price":0, "meta":{"city":"北京"}, "tags":[]},
 {"title":"MySQL 批量测试", "value":3, "enabled":True, "price":None, "meta":{"city":"杭州"}, "tags":["中文"]},
 {"title":"MySQL 批量测试", "value":4, "enabled":False, "price":9.99, "meta":{"city":"深圳"}, "tags":["test"]},
])
print(f"Master acknowledged {count} MySQL results", flush=True)
