

import logging
import re
from typing import List, Dict, Any, Tuple

from sqlalchemy.orm import Session
from sqlalchemy import text

from app.models.analytics import (
    AggregateQuery,
    DATASET_GROUP_BY_COLUMNS,
    DATASET_METRIC_COLUMNS,
    ALLOWED_AGG_FUNCTIONS,
    ALLOWED_DATASETS,
)

logger = logging.getLogger(__name__)

_DATASET_TABLE_MAP = {
    "sales": ,
    "user_behavior": ,
    "inventory": ,
    "finance": ,
}

_COLUMN_NAME_PATTERN = re.compile(r'^[a-z][a-z0-9_]{0,63}$')

class QueryBuildError(ValueError):
    pass

def _validate_column_name(col: str) -> str:
    
    if not _COLUMN_NAME_PATTERN.match(col):
        raise QueryBuildError(f"列名格式非法: {col!r}")
    return col

def _validate_group_by_columns(dataset: str, columns: List[str]) -> List[str]:
    allowed = DATASET_GROUP_BY_COLUMNS.get(dataset, set())
    if not allowed:
        raise QueryBuildError(f"数据集 {dataset!r} 无 GROUP BY 列定义")

    validated = []
    for col in columns:

        if col not in allowed:
            raise QueryBuildError(
                f"列 {col!r} 不允许用于 GROUP BY，允许: {sorted(allowed)}"
            )

        validated.append(_validate_column_name(col))

    return validated

def _validate_metric(dataset: str, column: str, agg_func: str) -> Tuple[str, str]:
    allowed_cols = DATASET_METRIC_COLUMNS.get(dataset, set())

    if column not in allowed_cols:
        raise QueryBuildError(
            f"指标列 {column!r} 不在允许列表中，允许: {sorted(allowed_cols)}"
        )

    agg_upper = agg_func.upper()
    if agg_upper not in ALLOWED_AGG_FUNCTIONS:
        raise QueryBuildError(
            f"聚合函数 {agg_func!r} 不支持，允许: {ALLOWED_AGG_FUNCTIONS}"
        )

    _validate_column_name(column)

    return _validate_column_name(column), agg_upper

class AnalyticsRepository:
    

    def __init__(self, db_session: Session):
        self._session = db_session

    def execute_aggregate_query(self, query: AggregateQuery) -> List[Dict[str, Any]]:
        dataset = query.dataset
        if dataset not in ALLOWED_DATASETS:
            raise QueryBuildError(f"不支持的数据集: {dataset!r}")

        table_name = _DATASET_TABLE_MAP[dataset]

        try:
            safe_group_cols = _validate_group_by_columns(dataset, query.group_by_columns)
        except QueryBuildError as e:
            logger.warning("GROUP BY 列名校验失败: %s", str(e))
            raise

        select_exprs = []
        for metric in query.metrics:
            col = metric.get("column", "")
            agg = metric.get("agg", "COUNT")
            try:
                safe_col, safe_agg = _validate_metric(dataset, col, agg)
            except QueryBuildError as e:
                logger.warning("聚合指标校验失败: %s", str(e))
                raise
            select_exprs.append(f"{safe_agg}({safe_col}) AS {safe_agg.lower()}_{safe_col}")

        if not select_exprs:
            raise QueryBuildError("至少需要一个聚合指标")

        group_by_select = ", ".join(safe_group_cols)
        metric_select = ", ".join(select_exprs)
        group_by_clause = ", ".join(safe_group_cols)

        bind_params: Dict[str, Any] = {
            "start_date": query.start_date,
            "end_date": query.end_date,
            "row_limit": min(query.limit, 10000),
        }

        sql = f"""
            SELECT
                {group_by_select},
                {metric_select}
            FROM {table_name}
            WHERE
                record_date BETWEEN :start_date AND :end_date
                AND deleted_at IS NULL
            GROUP BY {group_by_clause}
            LIMIT :row_limit
        """

        logger.debug("执行聚合查询: dataset=%s, sql=%s", dataset, sql)

        try:
            rows = self._session.execute(text(sql), bind_params).fetchall()
        except Exception as e:
            logger.error("聚合查询失败: dataset=%s, error=%s", dataset, str(e))
            raise

        return [dict(row._mapping) for row in rows]
