

import logging
from typing import Any, Optional, List, Dict, Callable

from app.repositories.cache_repo import QueryCacheRepository

logger = logging.getLogger(__name__)

_CACHE_BYPASS_DATASETS = set()
_MAX_CACHEABLE_ROWS = 50000

class CacheService:
    

    def __init__(self):
        self._repo = QueryCacheRepository()

    def get_or_execute(
        self,
        dataset: str,
        group_by_columns: List[str],
        metrics: List[Dict[str, str]],
        start_date: str,
        end_date: str,
        filters: Dict[str, Any],
        executor: Callable[[], Any],
        ttl: int = 300,
    ) -> Any:
        if dataset in _CACHE_BYPASS_DATASETS:
            logger.debug("数据集 %r 不使用缓存，直接查询", dataset)
            return executor()

        cached = self._repo.get_query_result(
            dataset, group_by_columns, metrics,
            start_date, end_date, filters,
        )
        if cached is not None:
            logger.info("缓存命中: dataset=%s", dataset)
            return cached

        result = executor()

        if self._is_cacheable(result):
            self._repo.set_query_result(
                dataset, group_by_columns, metrics,
                start_date, end_date, filters,
                result, ttl,
            )
        else:
            logger.debug("查询结果超出缓存阈值，跳过缓存写入: dataset=%s", dataset)

        return result

    def _is_cacheable(self, result: Any) -> bool:
        
        if result is None:
            return False
        if isinstance(result, dict):
            rows = result.get("rows", [])
            return len(rows) <= _MAX_CACHEABLE_ROWS
        if isinstance(result, list):
            return len(result) <= _MAX_CACHEABLE_ROWS
        return True

    def invalidate_query_cache(self, dataset: str) -> int:
        
        return self._repo.flush_dataset_cache(dataset)

    def get_dashboard_config(self, dashboard_id: str) -> Optional[Any]:
        
        return self._repo.get_dashboard_config(dashboard_id)

    def set_dashboard_config(self, dashboard_id: str, config: Any) -> bool:
        
        return self._repo.set_dashboard_config(dashboard_id, config)

    def invalidate_dashboard_config(self, dashboard_id: str) -> bool:
        
        return self._repo.invalidate_dashboard(dashboard_id)

    def get_report_result(self, report_key: str) -> Optional[Any]:
        
        return self._repo.get_report_result(report_key)

    def set_report_result(self, report_key: str, result: Any) -> bool:
        
        return self._repo.set_report_result(report_key, result)
