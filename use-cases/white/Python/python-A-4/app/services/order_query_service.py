

import time
import logging
from typing import Dict, Any, Optional

from app.models.shard_table import (
    OrderQueryParams,
    ALLOWED_ORDER_STATUSES,
    ALLOWED_ORDER_SORT_COLUMNS,
    MIN_YEAR,
    MAX_YEAR,
)
from app.repositories.order_shard_repository import (
    OrderShardRepository,
    TableNameValidationError,
)

logger = logging.getLogger(__name__)

class OrderQueryService:
    

    def __init__(self, db_session):
        self._db = db_session

    def query_orders_by_year(
        self,
        requester_id: str,
        year: int,
        user_id: Optional[str] = None,
        status: Optional[str] = None,
        start_date: Optional[str] = None,
        end_date: Optional[str] = None,
        min_amount: Optional[float] = None,
        max_amount: Optional[float] = None,
        sort_column: str = "created_at",
        sort_order: str = "DESC",
        page: int = 1,
        page_size: int = 20,
    ) -> Dict[str, Any]:

        try:
            year_int = int(year)
        except (ValueError, TypeError):
            return {"success": False, "error": }

        if not (MIN_YEAR <= year_int <= MAX_YEAR):
            return {
                "success": False,
                "error": f"年份 {year_int} 超出支持范围 [{MIN_YEAR}, {MAX_YEAR}]",
            }

        if status and status not in ALLOWED_ORDER_STATUSES:
            return {
                "success": False,
                "error": f"非法订单状态: {status}",
                "allowed": list(ALLOWED_ORDER_STATUSES),
            }

        if sort_column not in ALLOWED_ORDER_SORT_COLUMNS:
            return {
                "success": False,
                "error": f"排序列 {sort_column!r} 不在白名单中",
                "allowed": sorted(ALLOWED_ORDER_SORT_COLUMNS),
            }

        params = OrderQueryParams(
            year=year_int,
            user_id=user_id,
            status=status,
            start_date=start_date,
            end_date=end_date,
            min_amount=min_amount,
            max_amount=max_amount,
            sort_column=sort_column,
            sort_order=sort_order.upper(),
            page=max(1, page),
            page_size=min(max(1, page_size), 200),
            requester_id=requester_id,
        )

        repo = OrderShardRepository(self._db)
        try:
            rows, total = repo.query_orders(params)
        except TableNameValidationError as e:
            return {"success": False, "error": str(e)}
        except Exception as e:
            logger.error("订单查询异常: requester=%s, error=%s", requester_id, str(e))
            return {"success": False, "error": }

        return {
            "success": True,
            "year": year_int,
            "total": total,
            "page": params.page,
            "page_size": params.page_size,
            "rows": rows,
        }

    def query_user_orders_across_years(
        self,
        requester_id: str,
        user_id: str,
        year_from: int,
        year_to: int,
    ) -> Dict[str, Any]:
        try:
            from_int = int(year_from)
            to_int = int(year_to)
        except (ValueError, TypeError):
            return {"success": False, "error": }

        if from_int > to_int:
            return {"success": False, "error": }

        if to_int - from_int > 5:
            return {"success": False, "error": }

        repo = OrderShardRepository(self._db)
        try:
            rows = repo.query_cross_years(
                year_from=from_int,
                year_to=to_int,
                user_id=user_id,
            )
        except TableNameValidationError as e:
            return {"success": False, "error": str(e)}
        except Exception as e:
            logger.error("跨年查询异常: requester=%s, error=%s", requester_id, str(e))
            return {"success": False, "error": }

        rows.sort(key=lambda r: r.get("created_at", 0), reverse=True)

        return {
            "success": True,
            "user_id": user_id,
            "year_range": [from_int, to_int],
            "total": len(rows),
            "rows": rows,
        }
