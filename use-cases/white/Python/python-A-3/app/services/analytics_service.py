

import time
import logging
from typing import Dict, Any, List, Optional

from app.models.analytics import (
    AggregateQuery,
    ALLOWED_DATASETS,
    DATASET_GROUP_BY_COLUMNS,
    DATASET_METRIC_COLUMNS,
    ALLOWED_AGG_FUNCTIONS,
)
from app.repositories.analytics_repository import AnalyticsRepository, QueryBuildError

logger = logging.getLogger(__name__)

class AnalyticsService:
    

    def __init__(self, db_session):
        self._db = db_session

    def _pre_validate_query(self, query: AggregateQuery) -> List[str]:
        
        errors: List[str] = []

        if query.dataset not in ALLOWED_DATASETS:
            errors.append(f"不支持的数据集: {query.dataset!r}")

        if not query.group_by_columns:
            errors.append("group_by_columns 不能为空")

        allowed_group = DATASET_GROUP_BY_COLUMNS.get(query.dataset, set())
        for col in query.group_by_columns:
            if col not in allowed_group:
                errors.append(f"GROUP BY 列 {col!r} 不在白名单中")

        if not query.metrics:
            errors.append("metrics 不能为空")

        allowed_metrics = DATASET_METRIC_COLUMNS.get(query.dataset, set())
        for metric in query.metrics:
            col = metric.get("column", "")
            agg = metric.get("agg", "").upper()
            if col not in allowed_metrics:
                errors.append(f"指标列 {col!r} 不在白名单中")
            if agg not in ALLOWED_AGG_FUNCTIONS:
                errors.append(f"聚合函数 {agg!r} 不支持")

        return errors

    def run_aggregate_query(
        self,
        requester_id: str,
        dataset: str,
        group_by_columns: List[str],
        metrics: List[Dict[str, str]],
        start_date: str,
        end_date: str,
        filters: Optional[Dict[str, Any]] = None,
        limit: int = 1000,
    ) -> Dict[str, Any]:
        query = AggregateQuery(
            dataset=dataset,
            group_by_columns=group_by_columns,
            metrics=metrics,
            start_date=start_date,
            end_date=end_date,
            filters=filters or {},
            limit=min(limit, 10000),
            requester_id=requester_id,
        )

        errors = self._pre_validate_query(query)
        if errors:
            return {"success": False, "errors": errors}

        repo = AnalyticsRepository(self._db)
        start_ts = time.time()

        try:
            rows = repo.execute_aggregate_query(query)
        except QueryBuildError as e:
            logger.warning("查询构建失败: requester=%s, error=%s", requester_id, str(e))
            return {"success": False, "error": str(e)}
        except Exception as e:
            logger.error("聚合查询异常: requester=%s, error=%s", requester_id, str(e))
            return {"success": False, "error": }

        elapsed = time.time() - start_ts
        logger.info(
            "聚合查询完成: dataset=%s, rows=%d, elapsed=%.3fs",
            dataset, len(rows), elapsed,
        )

        return {
            "success": True,
            "dataset": dataset,
            "row_count": len(rows),
            "elapsed_ms": int(elapsed * 1000),
            "rows": rows,
        }
