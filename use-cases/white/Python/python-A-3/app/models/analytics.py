

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any

DATASET_SALES = "sales"
DATASET_USER_BEHAVIOR = "user_behavior"
DATASET_INVENTORY = "inventory"
DATASET_FINANCE = "finance"

ALLOWED_DATASETS = {DATASET_SALES, DATASET_USER_BEHAVIOR, DATASET_INVENTORY, DATASET_FINANCE}

AGG_SUM = "SUM"
AGG_COUNT = "COUNT"
AGG_AVG = "AVG"
AGG_MAX = "MAX"
AGG_MIN = "MIN"

ALLOWED_AGG_FUNCTIONS = {AGG_SUM, AGG_COUNT, AGG_AVG, AGG_MAX, AGG_MIN}

DATASET_GROUP_BY_COLUMNS = {
    DATASET_SALES: {
        "date", "week", "month", "year",
        "product_id", "category_id", "region_id",
        "channel", "salesperson_id",
    },
    DATASET_USER_BEHAVIOR: {
        "date", "event_type", "device_type",
        "platform", "country", "province",
    },
    DATASET_INVENTORY: {
        "date", "warehouse_id", "product_id",
        "category_id", "supplier_id",
    },
    DATASET_FINANCE: {
        "date", "month", "quarter", "year",
        "department_id", "cost_center", "currency",
    },
}

DATASET_METRIC_COLUMNS = {
    DATASET_SALES: {
        "revenue", "quantity", "discount_amount",
        "order_count", "avg_order_value", "profit",
    },
    DATASET_USER_BEHAVIOR: {
        "session_count", "page_views", "duration_seconds",
        "conversion_count", "bounce_count",
    },
    DATASET_INVENTORY: {
        "stock_quantity", "inbound_quantity", "outbound_quantity",
        "turnover_days", "stock_value",
    },
    DATASET_FINANCE: {
        "revenue", "cost", "profit", "expense",
        "tax_amount", "net_income",
    },
}

@dataclass
class AggregateQuery:
    
    dataset: str
    group_by_columns: List[str]
    metrics: List[Dict[str, str]]
    start_date: str
    end_date: str
    filters: Dict[str, Any] = field(default_factory=dict)
    having: Optional[Dict[str, Any]] = None
    limit: int = 1000
    requester_id: str = ""
