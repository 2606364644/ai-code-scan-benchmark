

import logging
from typing import List, Dict, Any, Optional

from sqlalchemy.orm import Session
from sqlalchemy import text

from app.utils.table_router import get_table_name, TableRouteError
from app.models.reconcile import ReconcileRecord

logger = logging.getLogger(__name__)

_ALLOWED_STATUSES = {"pending", "paid", "completed", "refunded", "cancelled"}

class ReconcileRepository:
    

    def __init__(self, db_session: Session):
        self._session = db_session

    def fetch_orders_for_year(
        self,
        year: int,
        merchant_id: Optional[str] = None,
        status: Optional[str] = None,
    ) -> List[Dict[str, Any]]:

        try:
            table_name = get_table_name(year)
        except TableRouteError as exc:
            logger.warning("对账分表路由失败: year=%s, error=%s", year, exc)
            raise

        where_clauses = ["deleted_at IS NULL"]
        bind_params: Dict[str, Any] = {}

        if merchant_id:
            where_clauses.append("merchant_id = :merchant_id")
            bind_params["merchant_id"] = str(merchant_id)

        if status:
            if status not in _ALLOWED_STATUSES:
                raise ValueError(f"非法状态过滤值: {status!r}")
            where_clauses.append("status = :status")
            bind_params["status"] = status

        where_str = " AND ".join(where_clauses)

        sql = f"""
            SELECT order_no, merchant_id, total_amount, status,
                   created_at, reconcile_flag, diff_amount
            FROM {table_name}
            WHERE {where_str}
            ORDER BY created_at DESC
        """

        try:
            rows = self._session.execute(text(sql), bind_params).fetchall()
        except Exception as exc:
            logger.error("对账查询失败: table=%s, error=%s", table_name, exc)
            raise

        result = []
        for row in rows:
            m = dict(row._mapping)
            result.append(ReconcileRecord(
                order_no=m.get("order_no", ""),
                year=year,
                table_name=table_name,
                amount=float(m.get("total_amount", 0)),
                status=m.get("status", ""),
                merchant_id=m.get("merchant_id", ""),
                created_at=float(m.get("created_at", 0)),
                reconcile_flag=bool(m.get("reconcile_flag", False)),
                diff_amount=float(m.get("diff_amount", 0)),
            ))

        logger.info("对账查询完成: table=%s, rows=%d", table_name, len(result))
        return result

    def fetch_orders_for_years(
        self,
        year_from: int,
        year_to: int,
        merchant_id: Optional[str] = None,
    ) -> List[ReconcileRecord]:
        all_records: List[ReconcileRecord] = []
        for year in range(year_from, year_to + 1):
            try:
                records = self.fetch_orders_for_year(year, merchant_id=merchant_id)
                all_records.extend(records)
            except TableRouteError:
                logger.warning("跳过非法年份分表: year=%d", year)
                continue
            except Exception as exc:
                logger.error("年份 %d 对账查询异常: %s", year, exc)
                continue

        return all_records
