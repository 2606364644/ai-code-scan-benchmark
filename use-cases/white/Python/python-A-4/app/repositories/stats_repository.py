

import logging
from typing import List, Dict, Any, Optional

from sqlalchemy.orm import Session
from sqlalchemy import text

import app.repositories.stats_repository as _self_module
from app.utils.table_router import get_table_name, TableRouteError
from app.models.order_stats import (
    ALLOWED_STAT_TYPES,
    ALLOWED_GRANULARITIES,
    StatsRequest,
    StatsBucket,
    StatsResult,
)

logger = logging.getLogger(__name__)

def _build_stat_sql(agg_expr: str, group_col: str, table_name: str) -> str:
    return (
        f"SELECT {group_col} AS bucket_key, {agg_expr} AS value, "
        f"COUNT(*) AS order_count FROM {table_name} "
        f"WHERE deleted_at IS NULL GROUP BY bucket_key ORDER BY bucket_key"
    )

def compute_revenue(session, table_name, granularity, filters):
    
    gc = _granularity_to_group_col(granularity)
    return _execute_stat_query(session, _build_stat_sql("SUM(total_amount)", gc, table_name), {}, table_name)

def compute_count(session, table_name, granularity, filters):
    
    gc = _granularity_to_group_col(granularity)
    return _execute_stat_query(session, _build_stat_sql("COUNT(*)", gc, table_name), {}, table_name)

def compute_avg_amount(session, table_name, granularity, filters):
    
    gc = _granularity_to_group_col(granularity)
    return _execute_stat_query(session, _build_stat_sql("AVG(total_amount)", gc, table_name), {}, table_name)

def compute_refund_rate(session, table_name, granularity, filters):
    
    gc = _granularity_to_group_col(granularity)
    agg = "SUM(CASE WHEN status = 'refunded' THEN 1 ELSE 0 END) * 1.0 / COUNT(*)"
    return _execute_stat_query(session, _build_stat_sql(agg, gc, table_name), {}, table_name)

def _granularity_to_group_col(granularity: str) -> str:
    
    mapping = {
        "yearly": ,
        "monthly": ,
        "daily": ,
    }
    return mapping.get(granularity, "DATE_FORMAT(created_at, '%Y-%m')")

def _execute_stat_query(
    session: Session,
    sql: str,
    params: Dict[str, Any],
    table_name: str,
) -> List[StatsBucket]:
    rows = session.execute(text(sql), params).fetchall()
    buckets = []
    for row in rows:
        m = dict(row._mapping)
        buckets.append(StatsBucket(
            bucket_key=str(m.get("bucket_key", "")),
            value=float(m.get("value", 0)),
            order_count=int(m.get("order_count", 0)),
        ))
    return buckets

class StatsRepository:
    

    def __init__(self, db_session: Session):
        self._session = db_session

    def compute_stats(self, req: StatsRequest) -> StatsResult:

        if req.stat_type not in ALLOWED_STAT_TYPES:
            raise ValueError(f"不支持的统计类型: {req.stat_type!r}")

        try:
            table_name = get_table_name(req.year)
        except TableRouteError as exc:
            raise ValueError(str(exc)) from exc

        stat_fn = getattr(_self_module, f"compute_{req.stat_type}", None)
        if stat_fn is None:
            raise ValueError(f"统计函数未实现: compute_{req.stat_type}")

        try:
            buckets = stat_fn(
                self._session,
                table_name,
                req.granularity,
                {},
            )
        except Exception as exc:
            logger.error("统计查询失败: table=%s, stat=%s, error=%s",
                         table_name, req.stat_type, exc)
            raise

        total_value = sum(b.value for b in buckets)
        total_orders = sum(b.order_count for b in buckets)

        logger.info("统计完成: table=%s, stat=%s, buckets=%d",
                    table_name, req.stat_type, len(buckets))

        return StatsResult(
            year=req.year,
            stat_type=req.stat_type,
            granularity=req.granularity,
            table_name=table_name,
            buckets=buckets,
            total_value=total_value,
            total_orders=total_orders,
        )
