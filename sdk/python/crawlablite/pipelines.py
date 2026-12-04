from .client import save_item


class CrawlablitePipeline:
    """Scrapy adapter. Scrapy itself is not a mandatory SDK dependency."""
    def process_item(self, item, spider):
        save_item(dict(item))
        return item
