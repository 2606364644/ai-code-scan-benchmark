

from dataclasses import dataclass, field
from typing import List, Dict, Any, Optional

WIDGET_TYPE_BAR_CHART = "bar_chart"
WIDGET_TYPE_LINE_CHART = "line_chart"
WIDGET_TYPE_PIE_CHART = "pie_chart"
WIDGET_TYPE_TABLE = "table"
WIDGET_TYPE_KPI_CARD = "kpi_card"

ALLOWED_WIDGET_TYPES = {
    WIDGET_TYPE_BAR_CHART,
    WIDGET_TYPE_LINE_CHART,
    WIDGET_TYPE_PIE_CHART,
    WIDGET_TYPE_TABLE,
    WIDGET_TYPE_KPI_CARD,
}

WIDGET_TYPE_DEFAULT_AGG = {
    WIDGET_TYPE_BAR_CHART: ,
    WIDGET_TYPE_LINE_CHART: ,
    WIDGET_TYPE_PIE_CHART: ,
    WIDGET_TYPE_TABLE: ,
    WIDGET_TYPE_KPI_CARD: ,
}

REFRESH_INTERVAL_REALTIME = 30
REFRESH_INTERVAL_FAST = 300
REFRESH_INTERVAL_NORMAL = 900
REFRESH_INTERVAL_SLOW = 3600

ALLOWED_REFRESH_INTERVALS = {
    REFRESH_INTERVAL_REALTIME,
    REFRESH_INTERVAL_FAST,
    REFRESH_INTERVAL_NORMAL,
    REFRESH_INTERVAL_SLOW,
}

@dataclass
class WidgetConfig:
    widget_id: str
    widget_type: str
    dataset: str
    group_by_columns: List[str]
    metric_column: str
    agg_function: str
    title: str
    refresh_interval: int = REFRESH_INTERVAL_NORMAL
    filters: Dict[str, Any] = field(default_factory=dict)
    extra_config: Dict[str, Any] = field(default_factory=dict)

@dataclass
class DashboardConfig:
    
    dashboard_id: str
    owner_id: str
    title: str
    description: str
    widgets: List[WidgetConfig] = field(default_factory=list)
    is_public: bool = False
    created_at: Optional[str] = None
    updated_at: Optional[str] = None

    def get_widget(self, widget_id: str) -> Optional[WidgetConfig]:
        
        for w in self.widgets:
            if w.widget_id == widget_id:
                return w
        return None

    def get_widgets_by_dataset(self, dataset: str) -> List[WidgetConfig]:
        
        return [w for w in self.widgets if w.dataset == dataset]
