

import hashlib
import json
import logging
from typing import Any, Optional, List, Dict

from app.infrastructure.cache import cache_get, cache_set, cache_delete, cache_flush_pattern

logger = logging.getLogger(__name__)

_CACHE_PREFIX_QUERY = "bi:query:"
_CACHE_PREFIX_DASHBOARD = "bi:dashboard:"
_CACHE_PREFIX_REPORT = "bi:report:"

_TTL_QUERY_RESULT = 300
_TTL_DASHBOARD_CONFIG = 1800
_TTL_REPORT_RESULT = 600

def _make_query_cache_key(
    dataset: str,
    group_by_columns: List[str],
    metrics: List[Dict[str, str]],
    start_date: str,
    end_date: str,
    filters: Dict[str, Any],
) -> str:
    payload = json.dumps({
        "dataset": dataset,
        "group_by": sorted(group_by_columns),
        "metrics": sorted(metrics, key=lambda m: f"{m.get('column')}_{m.get('agg')}"),
        "start_date": start_date,
        "end_date": end_date,
        "filters": {k: v for k, v in sorted(filters.items())},
    }, ensure_ascii=False, sort_keys=True)

    digest = hashlib.sha256(payload.encode()).hexdigest()[:32]
    return f"{_CACHE_PREFIX_QUERY}{dataset}:{digest}"

class QueryCacheRepository:
    

    def get_query_result(
        self,
        dataset: str,
        group_by_columns: List[str],
        metrics: List[Dict[str, str]],
        start_date: str,
        end_date: str,
        filters: Dict[str, Any] = None,
    ) -> Optional[Any]:
        
        key = _make_query_cache_key(
            dataset, group_by_columns, metrics,
            start_date, end_date, filters or {},
        )
        result = cache_get(key)
        if result is not None:
            logger.debug("查询缓存命中: key=%s", key)
        return result

    def set_query_result(
        self,
        dataset: str,
        group_by_columns: List[str],
        metrics: List[Dict[str, str]],
        start_date: str,
        end_date: str,
        filters: Dict[str, Any],
        result: Any,
        ttl: int = _TTL_QUERY_RESULT,
    ) -> bool:
        
        key = _make_query_cache_key(
            dataset, group_by_columns, metrics,
            start_date, end_date, filters,
        )
        success = cache_set(key, result, ttl)
        if success:
            logger.debug("查询结果已缓存: key=%s, ttl=%ds", key, ttl)
        return success

    def get_dashboard_config(self, dashboard_id: str) -> Optional[Any]:
        
        key = f"{_CACHE_PREFIX_DASHBOARD}{dashboard_id}"
        return cache_get(key)

    def set_dashboard_config(self, dashboard_id: str, config: Any) -> bool:
        
        key = f"{_CACHE_PREFIX_DASHBOARD}{dashboard_id}"
        return cache_set(key, config, _TTL_DASHBOARD_CONFIG)

    def invalidate_dashboard(self, dashboard_id: str) -> bool:
        
        key = f"{_CACHE_PREFIX_DASHBOARD}{dashboard_id}"
        return cache_delete(key)

    def get_report_result(self, report_key: str) -> Optional[Any]:
        
        key = f"{_CACHE_PREFIX_REPORT}{report_key}"
        return cache_get(key)

    def set_report_result(self, report_key: str, result: Any) -> bool:
        
        key = f"{_CACHE_PREFIX_REPORT}{report_key}"
        return cache_set(key, result, _TTL_REPORT_RESULT)

    def flush_dataset_cache(self, dataset: str) -> int:
        
        pattern = f"{_CACHE_PREFIX_QUERY}{dataset}:*"
        count = cache_flush_pattern(pattern)
        logger.info("已清除数据集 %r 的查询缓存 %d 条", dataset, count)
        return count
