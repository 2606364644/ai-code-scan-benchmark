

import logging
from typing import List, Optional, Dict, Any, Tuple

from sqlalchemy.orm import Session
from sqlalchemy import text, inspect

from app.models.data_export import (
    ExportQuery,
    MODULE_SORTABLE_COLUMNS,
    ALLOWED_SORT_ORDERS,
    MODULE_ORDER,
    MODULE_PRODUCT,
    MODULE_USER,
    MODULE_TRANSACTION,
)

logger = logging.getLogger(__name__)

_MODULE_MODEL_MAP = {
    MODULE_ORDER: ,
    MODULE_PRODUCT: ,
    MODULE_USER: ,
    MODULE_TRANSACTION: ,
}

_MODULE_TABLE_MAP = {
    MODULE_ORDER: ,
    MODULE_PRODUCT: ,
    MODULE_USER: ,
    MODULE_TRANSACTION: ,
}

class SortColumnValidationError(ValueError):
    pass

def _validate_sort_column(module: str, sort_column: str) -> str:
    allowed = MODULE_SORTABLE_COLUMNS.get(module, set())
    if not allowed:
        raise SortColumnValidationError(f"模块 {module!r} 无可排序列定义")

    if sort_column not in allowed:
        logger.warning(
            "非法排序列名: module=%s, column=%r, allowed=%s",
            module, sort_column, allowed,
        )
        raise SortColumnValidationError(
            f"列 {sort_column!r} 不允许排序，允许列: {sorted(allowed)}"
        )

    return sort_column

def _validate_sort_order(sort_order: str) -> str:
    
    order_upper = sort_order.upper()
    if order_upper not in ALLOWED_SORT_ORDERS:
        raise SortColumnValidationError(
            f"非法排序方向: {sort_order!r}，只允许 ASC 或 DESC"
        )
    return order_upper

class ExportDataRepository:
    

    def __init__(self, db_session: Session):
        self._session = db_session

    def fetch_export_data(self, query: ExportQuery) -> Tuple[List[dict], int]:
        module = query.module

        try:
            safe_column = _validate_sort_column(module, query.sort_column)
            safe_order = _validate_sort_order(query.sort_order)
        except SortColumnValidationError as e:
            logger.error("排序参数校验失败: %s", str(e))
            raise

        table_name = _MODULE_TABLE_MAP[module]

        offset = (query.page - 1) * query.page_size

        base_sql = f"""
            SELECT *
            FROM {table_name}
            WHERE deleted_at IS NULL
            ORDER BY {safe_column} {safe_order}
            LIMIT :limit OFFSET :offset
        """

        count_sql = f"""
            SELECT COUNT(*) AS total
            FROM {table_name}
            WHERE deleted_at IS NULL
        """

        try:
            rows = self._session.execute(
                text(base_sql),
                {"limit": query.page_size, "offset": offset},
            ).fetchall()

            total = self._session.execute(text(count_sql)).scalar()
        except Exception as e:
            logger.error("数据查询失败: module=%s, error=%s", module, str(e))
            raise

        result = [dict(row._mapping) for row in rows]
        return result, total or 0

    def fetch_with_dynamic_filters(
        self,
        query: ExportQuery,
        filter_map: Dict[str, Any],
    ) -> Tuple[List[dict], int]:
        module = query.module

        try:
            safe_column = _validate_sort_column(module, query.sort_column)
            safe_order = _validate_sort_order(query.sort_order)
        except SortColumnValidationError:
            raise

        table_name = _MODULE_TABLE_MAP[module]
        allowed_filter_cols = MODULE_SORTABLE_COLUMNS.get(module, set())

        where_clauses = ["deleted_at IS NULL"]
        bind_params: Dict[str, Any] = {}

        for col, val in filter_map.items():

            if col not in allowed_filter_cols:
                logger.warning("过滤列名不在白名单: module=%s, col=%r", module, col)
                continue
            param_key = f"filter_{col}"
            where_clauses.append(f"{col} = :{param_key}")
            bind_params[param_key] = val

        where_str = " AND ".join(where_clauses)
        offset = (query.page - 1) * query.page_size
        bind_params["limit"] = query.page_size
        bind_params["offset"] = offset

        sql = f"""
            SELECT *
            FROM {table_name}
            WHERE {where_str}
            ORDER BY {safe_column} {safe_order}
            LIMIT :limit OFFSET :offset
        """

        rows = self._session.execute(text(sql), bind_params).fetchall()
        count_sql = f"SELECT COUNT(*) FROM {table_name} WHERE {where_str}"
        total = self._session.execute(
            text(count_sql),
            {k: v for k, v in bind_params.items() if k not in ("limit", "offset")},
        ).scalar()

        return [dict(row._mapping) for row in rows], total or 0
