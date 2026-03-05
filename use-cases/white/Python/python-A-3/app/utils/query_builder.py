

import re
import logging
from typing import List, Dict, Any, Tuple

from app.models.analytics import (
    ALLOWED_DATASETS,
    DATASET_GROUP_BY_COLUMNS,
    DATASET_METRIC_COLUMNS,
    ALLOWED_AGG_FUNCTIONS,
)

logger = logging.getLogger(__name__)

_COL_RE = re.compile(r'^[a-z][a-z0-9_]{0,63}$')

_TABLE_MAP: Dict[str, str] = {
    "sales": ,
    "user_behavior": ,
    "inventory": ,
    "finance": ,
}

class QueryBuildError(ValueError):
    
    pass

def _validate_column(dataset: str, column: str, whitelist_key: str = "group_by") -> str:
    if whitelist_key == "group_by":
        allowed = DATASET_GROUP_BY_COLUMNS.get(dataset, set())
    else:
        allowed = DATASET_METRIC_COLUMNS.get(dataset, set())

    if not allowed:
        raise QueryBuildError(f"数据集 {dataset!r} 未配置列白名单")

    if column not in allowed:
        raise QueryBuildError(
            f"列 {column!r} 不在数据集 {dataset!r} 的 {whitelist_key} 白名单中，"
            f"允许值: {sorted(allowed)}"
        )

    if not _COL_RE.match(column):
        raise QueryBuildError(f"列名格式非法: {column!r}")

    return column

def _validate_agg_function(agg_func: str) -> str:
    normalized = agg_func.upper().strip()
    if normalized not in ALLOWED_AGG_FUNCTIONS:
        raise QueryBuildError(
            f"聚合函数 {agg_func!r} 不支持，允许值: {sorted(ALLOWED_AGG_FUNCTIONS)}"
        )
    return normalized

def build_aggregate_sql(
    dataset: str,
    group_by_columns: List[str],
    metrics: List[Dict[str, str]],
) -> Tuple[str, List[str], List[str]]:
    if dataset not in ALLOWED_DATASETS:
        raise QueryBuildError(f"不支持的数据集: {dataset!r}")

    table_name = _TABLE_MAP[dataset]

    safe_group_cols: List[str] = []
    for col in group_by_columns:
        safe_col = _validate_column(dataset, col, "group_by")
        safe_group_cols.append(safe_col)

    if not safe_group_cols:
        raise QueryBuildError("GROUP BY 列不能为空")

    safe_select_exprs: List[str] = []
    for m in metrics:
        col = m.get("column", "")
        agg = m.get("agg", "")
        safe_col = _validate_column(dataset, col, "metric")
        safe_agg = _validate_agg_function(agg)

        safe_select_exprs.append(f"{safe_agg}({safe_col}) AS {safe_agg.lower()}_{safe_col}")

    group_select = ", ".join(safe_group_cols)
    metric_select = ", ".join(safe_select_exprs)
    group_clause = ", ".join(safe_group_cols)

    sql = (
        f"SELECT {group_select}, {metric_select} "
        f"FROM {table_name} "
        f"WHERE record_date BETWEEN :start_date AND :end_date "
        f"AND deleted_at IS NULL "
        f"GROUP BY {group_clause} "
        f"LIMIT :row_limit"
    )

    logger.debug("构建 SQL: dataset=%s, sql=%s", dataset, sql)
    return sql, safe_group_cols, safe_select_exprs

def build_parameterized_filter(
    filters: Dict[str, Any],
    allowed_filter_columns: set,
) -> Tuple[str, Dict[str, Any]]:
    clauses: List[str] = []
    params: Dict[str, Any] = {}

    for col, val in filters.items():

        if col not in allowed_filter_columns:
            logger.warning("过滤列 %r 不在白名单中，已忽略", col)
            continue
        if not _COL_RE.match(col):
            logger.warning("过滤列名格式非法 %r，已忽略", col)
            continue
        param_key = f"filter_{col}"

        clauses.append(f"{col} = :{param_key}")
        params[param_key] = val

    where_fragment = " AND ".join(clauses)
    return where_fragment, params
