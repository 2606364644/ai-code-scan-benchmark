

import json
import logging
from typing import Optional, List, Dict, Any

from sqlalchemy.orm import Session
from sqlalchemy import text

from app.models.dashboard import DashboardConfig, WidgetConfig
from app.models.analytics import ALLOWED_DATASETS, ALLOWED_AGG_FUNCTIONS, DATASET_GROUP_BY_COLUMNS, DATASET_METRIC_COLUMNS

logger = logging.getLogger(__name__)

class DashboardRepository:
    

    def __init__(self, db_session: Session):
        self._session = db_session

    def get_dashboard_by_id(self, dashboard_id: str) -> Optional[DashboardConfig]:
        sql = text(
            "SELECT id, owner_id, title, description, is_public, "
            "created_at, updated_at "
            "FROM bi_dashboards "
            "WHERE id = :dashboard_id AND deleted_at IS NULL"
        )
        row = self._session.execute(sql, {"dashboard_id": dashboard_id}).fetchone()
        if not row:
            return None

        row_dict = dict(row._mapping)
        widgets = self._load_widgets(dashboard_id)

        return DashboardConfig(
            dashboard_id=row_dict["id"],
            owner_id=row_dict["owner_id"],
            title=row_dict["title"],
            description=row_dict.get("description", ""),
            widgets=widgets,
            is_public=bool(row_dict.get("is_public", False)),
            created_at=str(row_dict.get("created_at", "")),
            updated_at=str(row_dict.get("updated_at", "")),
        )

    def _load_widgets(self, dashboard_id: str) -> List[WidgetConfig]:
        sql = text(
            "SELECT widget_id, widget_type, dataset, group_by_columns, "
            "metric_column, agg_function, title, refresh_interval, filters "
            "FROM bi_widgets "
            "WHERE dashboard_id = :dashboard_id AND deleted_at IS NULL "
            "ORDER BY sort_order ASC"
        )
        rows = self._session.execute(sql, {"dashboard_id": dashboard_id}).fetchall()

        widgets: List[WidgetConfig] = []
        for row in rows:
            r = dict(row._mapping)
            widget = self._deserialize_widget(r)
            if widget:
                widgets.append(widget)

        return widgets

    def _deserialize_widget(self, row: Dict[str, Any]) -> Optional[WidgetConfig]:
        dataset = row.get("dataset", "")
        if dataset not in ALLOWED_DATASETS:
            logger.warning("组件配置中存在非法数据集: %r，已跳过", dataset)
            return None

        try:
            group_by_columns = json.loads(row.get("group_by_columns", "[]"))
        except (json.JSONDecodeError, TypeError):
            logger.warning("组件 %r 的 group_by_columns 解析失败", row.get("widget_id"))
            return None

        allowed_group = DATASET_GROUP_BY_COLUMNS.get(dataset, set())
        for col in group_by_columns:
            if col not in allowed_group:
                logger.warning("组件配置中列 %r 不在数据集 %r 白名单，已跳过", col, dataset)
                return None

        metric_column = row.get("metric_column", "")
        allowed_metrics = DATASET_METRIC_COLUMNS.get(dataset, set())
        if metric_column not in allowed_metrics:
            logger.warning("组件配置中指标列 %r 不在白名单，已跳过", metric_column)
            return None

        agg_function = row.get("agg_function", "SUM").upper()
        if agg_function not in ALLOWED_AGG_FUNCTIONS:
            logger.warning("组件配置中聚合函数 %r 不支持，已跳过", agg_function)
            return None

        try:
            filters = json.loads(row.get("filters", "{}") or "{}")
        except (json.JSONDecodeError, TypeError):
            filters = {}

        return WidgetConfig(
            widget_id=row["widget_id"],
            widget_type=row.get("widget_type", "table"),
            dataset=dataset,
            group_by_columns=group_by_columns,
            metric_column=metric_column,
            agg_function=agg_function,
            title=row.get("title", ""),
            refresh_interval=int(row.get("refresh_interval", 900)),
            filters=filters,
        )

    def list_dashboards_by_owner(self, owner_id: str) -> List[Dict[str, Any]]:
        
        sql = text(
            "SELECT id, title, description, is_public, updated_at "
            "FROM bi_dashboards "
            "WHERE owner_id = :owner_id AND deleted_at IS NULL "
            "ORDER BY updated_at DESC LIMIT 100"
        )
        rows = self._session.execute(sql, {"owner_id": owner_id}).fetchall()
        return [dict(r._mapping) for r in rows]
