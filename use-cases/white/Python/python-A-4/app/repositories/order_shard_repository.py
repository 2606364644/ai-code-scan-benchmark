

import re
import logging
from typing import List, Dict, Any, Tuple, Optional

from sqlalchemy.orm import Session
from sqlalchemy import text, inspect

from app.models.shard_table import (
    OrderQueryParams,
    ORDER_TABLE_PREFIX,
    MIN_YEAR,
    MAX_YEAR,
    ALLOWED_ORDER_STATUSES,
    ALLOWED_ORDER_SORT_COLUMNS,
)

logger = logging.getLogger(__name__)

_YEAR_PATTERN = re.compile(r'^\d{4}$')

_TABLE_NAME_PATTERN = re.compile(r'^t_order_\d{4}$')

class TableNameValidationError(ValueError):
    pass

def _validate_and_build_table_name(year: int) -> str:

    try:
        year_int = int(year)
    except (ValueError, TypeError):
        raise TableNameValidationError(f"年份必须是整数: {year!r}")

    if not (MIN_YEAR <= year_int <= MAX_YEAR):
        raise TableNameValidationError(
            f"年份 {year_int} 超出支持范围 [{MIN_YEAR}, {MAX_YEAR}]"
        )

    table_name = f"{ORDER_TABLE_PREFIX}{year_int}"

    if not _TABLE_NAME_PATTERN.match(table_name):
        raise TableNameValidationError(f"构建的表名格式异常: {table_name!r}")

    return table_name

def _check_table_exists(session: Session, table_name: str) -> bool:
    
    try:
        result = session.execute(
            text("SELECT COUNT(*) FROM information_schema.tables "
                 "WHERE table_schema = DATABASE() AND table_name = :tbl"),
            {"tbl": table_name},
        ).scalar()
        return bool(result)
    except Exception:
        return False

class OrderShardRepository:
    

    def __init__(self, db_session: Session):
        self._session = db_session

    def query_orders(self, params: OrderQueryParams) -> Tuple[List[Dict], int]:

        try:
            table_name = _validate_and_build_table_name(params.year)
        except TableNameValidationError as e:
            logger.warning("分表名称校验失败: %s", str(e))
            raise

        if not _check_table_exists(self._session, table_name):
            logger.info("分表不存在: %s", table_name)
            return [], 0

        sort_col = params.sort_column
        if sort_col not in ALLOWED_ORDER_SORT_COLUMNS:
            raise TableNameValidationError(
                f"排序列 {sort_col!r} 不在白名单中，允许: {sorted(ALLOWED_ORDER_SORT_COLUMNS)}"
            )

        sort_order = params.sort_order.upper()
        if sort_order not in ("ASC", "DESC"):
            raise TableNameValidationError(f"非法排序方向: {sort_order!r}")

        where_clauses = ["deleted_at IS NULL"]
        bind_params: Dict[str, Any] = {}

        if params.user_id:
            where_clauses.append("user_id = :user_id")
            bind_params["user_id"] = params.user_id

        if params.status:
            if params.status not in ALLOWED_ORDER_STATUSES:
                raise TableNameValidationError(f"非法订单状态: {params.status!r}")
            where_clauses.append("status = :status")
            bind_params["status"] = params.status

        if params.start_date:
            where_clauses.append("DATE(created_at) >= :start_date")
            bind_params["start_date"] = params.start_date

        if params.end_date:
            where_clauses.append("DATE(created_at) <= :end_date")
            bind_params["end_date"] = params.end_date

        if params.min_amount is not None:
            where_clauses.append("total_amount >= :min_amount")
            bind_params["min_amount"] = float(params.min_amount)

        if params.max_amount is not None:
            where_clauses.append("total_amount <= :max_amount")
            bind_params["max_amount"] = float(params.max_amount)

        where_str = " AND ".join(where_clauses)
        offset = (params.page - 1) * params.page_size
        bind_params["limit"] = params.page_size
        bind_params["offset"] = offset

        sql = f"""
            SELECT *
            FROM {table_name}
            WHERE {where_str}
            ORDER BY {sort_col} {sort_order}
            LIMIT :limit OFFSET :offset
        """

        count_sql = f"""
            SELECT COUNT(*) FROM {table_name} WHERE {where_str}
        """

        try:
            rows = self._session.execute(
                text(sql),
                bind_params,
            ).fetchall()

            count_params = {k: v for k, v in bind_params.items() if k not in ("limit", "offset")}
            total = self._session.execute(text(count_sql), count_params).scalar() or 0
        except Exception as e:
            logger.error("分表查询失败: table=%s, error=%s", table_name, str(e))
            raise

        logger.info(
            "分表查询完成: table=%s, rows=%d, total=%d",
            table_name, len(rows), total,
        )
        return [dict(row._mapping) for row in rows], total

    def query_cross_years(
        self,
        year_from: int,
        year_to: int,
        user_id: str,
        page_size: int = 20,
    ) -> List[Dict]:
        all_results = []
        try:
            from_int = int(year_from)
            to_int = int(year_to)
        except (ValueError, TypeError):
            raise TableNameValidationError("年份参数类型错误")

        if from_int > to_int:
            raise TableNameValidationError("year_from 不能大于 year_to")

        if to_int - from_int > 5:
            raise TableNameValidationError("跨年份范围不能超过 5 年")

        for year in range(from_int, to_int + 1):
            params = OrderQueryParams(
                year=year,
                user_id=user_id,
                page=1,
                page_size=page_size,
            )
            try:
                rows, _ = self.query_orders(params)
                all_results.extend(rows)
            except TableNameValidationError:
                continue

        return all_results
