

import asyncio
import time
import logging
from typing import List, Dict, Any, Optional

from app.models.feed_subscription import (
    FeedSubscription,
    REFRESH_STRATEGY_ADAPTIVE,
    REFRESH_STRATEGY_FIXED,
    REFRESH_STRATEGY_MANUAL,
)
from app.utils.network_guard import check_url_safe

logger = logging.getLogger(__name__)

_ADAPTIVE_MIN_INTERVAL = 15 * 60
_ADAPTIVE_MAX_INTERVAL = 24 * 60 * 60

def _adaptive_next_interval(sub: FeedSubscription, last_had_new_items: bool) -> int:
    
    current = sub.fixed_interval_minutes * 60
    if last_had_new_items:
        new_interval = max(_ADAPTIVE_MIN_INTERVAL, int(current * 0.8))
    else:
        new_interval = min(_ADAPTIVE_MAX_INTERVAL, int(current * 1.2))
    return new_interval // 60

def _fixed_next_interval(sub: FeedSubscription, _last_had_new_items: bool) -> int:
    
    return sub.fixed_interval_minutes

def _manual_next_interval(sub: FeedSubscription, _last_had_new_items: bool) -> int:
    
    return 7 * 24 * 60

REFRESH_STRATEGIES = {
    REFRESH_STRATEGY_ADAPTIVE: _adaptive_next_interval,
    REFRESH_STRATEGY_FIXED: _fixed_next_interval,
    REFRESH_STRATEGY_MANUAL: _manual_next_interval,
}

class RefreshService:
    

    def __init__(self, http_fetcher, parser_service, item_repo, source_repo):
        self._http_fetcher = http_fetcher
        self._parser_service = parser_service
        self._item_repo = item_repo
        self._source_repo = source_repo

    async def get_active_feeds(self) -> List[FeedSubscription]:
        
        from app.repositories.feed_repo import SubscriptionRepository
        repo = SubscriptionRepository()
        return repo.find_all_active()

    async def refresh_single_feed(self, feed: FeedSubscription) -> Dict[str, Any]:
        result: Dict[str, Any] = {
            "feed_url": feed.feed_url,
            "success": False,
            "new_items": 0,
        }

        safe, reason = check_url_safe(feed.feed_url)
        if not safe:
            logger.warning("刷新时 URL 安全校验失败: url=%s, reason=%s", feed.feed_url, reason)
            result["error"] = f"URL 安全校验失败: {reason}"
            return result

        try:
            content, _, _ = await asyncio.get_event_loop().run_in_executor(
                None,
                lambda: self._http_fetcher.fetch(feed.feed_url),
            )
        except Exception as e:
            logger.error("抓取失败: url=%s, error=%s", feed.feed_url, str(e))
            result["error"] = str(e)
            return result

        if not content:
            result["success"] = True
            return result

        try:
            items, _ = self._parser_service.parse(
                content,
                source_id=feed.feed_url,
                max_items=200,
            )
        except ValueError as e:
            result["error"] = str(e)
            return result

        saved = self._item_repo.save_batch(items)
        result["success"] = True
        result["new_items"] = saved

        strategy_fn = REFRESH_STRATEGIES.get(
            feed.refresh_strategy, REFRESH_STRATEGIES[REFRESH_STRATEGY_FIXED]
        )
        new_interval = strategy_fn(feed, saved > 0)
        feed.fixed_interval_minutes = new_interval

        logger.info(
            "订阅源刷新完成: url=%s, new=%d, next_interval=%dmin",
            feed.feed_url, saved, new_interval,
        )
        return result

    async def refresh_all_feeds(self) -> List[Dict[str, Any]]:
        feeds = await self.get_active_feeds()
        if not feeds:
            logger.info("没有活跃的订阅源需要刷新")
            return []

        feeds_to_refresh = [
            f for f in feeds
            if f.refresh_strategy != REFRESH_STRATEGY_MANUAL
        ]

        logger.info("开始并发刷新 %d 个订阅源", len(feeds_to_refresh))
        tasks = [self.refresh_single_feed(feed) for feed in feeds_to_refresh]
        results = await asyncio.gather(*tasks, return_exceptions=True)

        output = []
        for feed, result in zip(feeds_to_refresh, results):
            if isinstance(result, Exception):
                output.append({
                    "feed_url": feed.feed_url,
                    "success": False,
                    "error": str(result),
                })
            else:
                output.append(result)

        success_count = sum(1 for r in output if isinstance(r, dict) and r.get("success"))
        logger.info("刷新完成: 成功=%d, 失败=%d", success_count, len(output) - success_count)
        return output
