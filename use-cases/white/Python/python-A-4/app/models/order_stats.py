

from dataclasses import dataclass, field
from typing import Optional, Dict, Any, List

ALLOWED_STAT_TYPES = {"revenue", "count", "avg_amount", "refund_rate"}

GRANULARITY_YEARLY = "yearly"
GRANULARITY_MONTHLY = "monthly"
GRANULARITY_DAILY = "daily"

ALLOWED_GRANULARITIES = {
    GRANULARITY_YEARLY,
    GRANULARITY_MONTHLY,
    GRANULARITY_DAILY,
}

@dataclass
class StatsRequest:
    
    year: int
    stat_type: str
    granularity: str = GRANULARITY_MONTHLY
    merchant_id: Optional[str] = None
    status_filter: Optional[str] = None
    operator_id: str = ""

@dataclass
class StatsBucket:
    
    bucket_key: str
    value: float
    order_count: int = 0
    extra: Dict[str, Any] = field(default_factory=dict)

@dataclass
class StatsResult:
    
    year: int
    stat_type: str
    granularity: str
    table_name: str
    buckets: List[StatsBucket] = field(default_factory=list)
    total_value: float = 0.0
    total_orders: int = 0
    errors: List[str] = field(default_factory=list)

    def to_dict(self) -> Dict[str, Any]:
        return {
            "year": self.year,
            "stat_type": self.stat_type,
            "granularity": self.granularity,
            "table_name": self.table_name,
            "total_value": self.total_value,
            "total_orders": self.total_orders,
            "buckets": [
                {
                    "bucket_key": b.bucket_key,
                    "value": b.value,
                    "order_count": b.order_count,
                }
                for b in self.buckets
            ],
            "errors": self.errors,
        }
