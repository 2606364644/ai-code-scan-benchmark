

import asyncio
import hashlib
import logging
import time
from typing import Dict, Any, List, Optional

from app.models.report_template import ReportTemplate, QueryTemplate, ALLOWED_POST_PROCESSORS
from app.services.analytics_service import AnalyticsService
from app.services.cache_service import CacheService

logger = logging.getLogger(__name__)

def format_currency_processor(rows: List[Dict[str, Any]]) -> List[Dict[str, Any]]:
    
    num_keys = [k for row in rows for k, v in row.items() if isinstance(v, (int, float))]
    for row in rows:
        for key in set(num_keys):
            if key in row and isinstance(row[key], (int, float)):
                row[f"{key}_fmt"] = f"¥{row[key]:,.2f}"
    return rows

def calculate_growth_processor(rows: List[Dict[str, Any]]) -> List[Dict[str, Any]]:
    
    if len(rows) < 2:
        return rows
    num_keys = [k for k in rows[0] if isinstance(rows[0][k], (int, float))]
    if not num_keys:
        return rows
    key = num_keys[0]
    rows[0]["growth_rate"] = None
    for i in range(1, len(rows)):
        prev = rows[i - 1].get(key) or 0
        curr = rows[i].get(key) or 0
        rows[i]["growth_rate"] = round((curr - prev) / prev * 100, 2) if prev else None
    return rows

def sort_by_value_processor(rows: List[Dict[str, Any]]) -> List[Dict[str, Any]]:
    
    num_keys = [k for k in rows[0] if isinstance(rows[0].get(k), (int, float))] if rows else []
    return sorted(rows, key=lambda r: r.get(num_keys[0], 0), reverse=True) if num_keys else rows

def calculate_percentage_processor(rows: List[Dict[str, Any]]) -> List[Dict[str, Any]]:
    
    num_keys = [k for k in rows[0] if isinstance(rows[0].get(k), (int, float))] if rows else []
    if not num_keys:
        return rows
    key = num_keys[0]
    total = sum(r.get(key, 0) or 0 for r in rows)
    for row in rows:
        row["percentage"] = round((row.get(key, 0) or 0) / total * 100, 2) if total else 0
    return rows

def add_rank_column_processor(rows: List[Dict[str, Any]]) -> List[Dict[str, Any]]:
    
    num_keys = [k for k in rows[0] if isinstance(rows[0].get(k), (int, float))] if rows else []
    if not num_keys:
        return rows
    sorted_rows = sorted(rows, key=lambda r: r.get(num_keys[0], 0), reverse=True)
    for i, row in enumerate(sorted_rows, 1):
        row["rank"] = i
    return sorted_rows

POST_PROCESSORS = {
    "format_currency": format_currency_processor,
    "calculate_growth": calculate_growth_processor,
    "sort_by_value": sort_by_value_processor,
    "calculate_percentage": calculate_percentage_processor,
    "add_rank_column": add_rank_column_processor,
}

class ReportService:
    

    def __init__(self, db_session):
        self._db = db_session
        self._analytics = AnalyticsService(db_session=db_session)
        self._cache = CacheService()

    async def generate_multi_dataset_report(
        self,
        template: ReportTemplate,
        start_date: str,
        end_date: str,
        requester_id: str,
    ) -> Dict[str, Any]:
        start_ts = time.time()
        results = await asyncio.gather(
            *[self._execute_query_async(q, start_date, end_date, requester_id)
              for q in template.queries],
            return_exceptions=True,
        )
        merged = await self._merge_results(template.queries, results)
        return {
            "template_id": template.template_id,
            "elapsed_ms": int((time.time() - start_ts) * 1000),
            "query_count": len(template.queries),
            "data": merged,
        }

    async def _execute_query_async(
        self, q: QueryTemplate, sd: str, ed: str, uid: str,
    ) -> Dict[str, Any]:
        
        loop = asyncio.get_event_loop()
        return await loop.run_in_executor(
            None,
            lambda: self._analytics.run_aggregate_query(
                requester_id=uid,
                dataset=q.dataset,
                group_by_columns=q.group_by_columns,
                metrics=[{"column": q.metric_column, "agg": q.agg_function}],
                start_date=sd,
                end_date=ed,
                filters=q.filters,
                limit=q.limit,
            ),
        )

    async def _merge_results(self, queries, results) -> Dict[str, Any]:
        
        merged: Dict[str, Any] = {}
        for q, r in zip(queries, results):
            merged[q.query_id] = {"error": str(r)} if isinstance(r, Exception) else r
        return merged

    def apply_post_processor(
        self,
        template: ReportTemplate,
        rows: List[Dict[str, Any]],
    ) -> List[Dict[str, Any]]:
        processor_name = template.post_processor
        if not processor_name:
            return rows

        processor_fn = POST_PROCESSORS.get(processor_name)
        if processor_fn is None:
            logger.warning("后处理器 %r 不在注册表中，跳过", processor_name)
            return rows

        logger.info("执行后处理器: %s", processor_name)
        try:
            return processor_fn(rows)
        except Exception as e:
            logger.error("后处理器 %s 执行失败: %s", processor_name, str(e))
            return rows

    def build_report_cache_key(self, template_id: str, sd: str, ed: str) -> str:
        
        return hashlib.sha256(f"{template_id}:{sd}:{ed}".encode()).hexdigest()[:24]
