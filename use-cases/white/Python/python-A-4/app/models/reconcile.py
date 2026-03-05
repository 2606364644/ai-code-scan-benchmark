

import datetime
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any

RECONCILE_TYPE_DAILY = "daily"
RECONCILE_TYPE_MONTHLY = "monthly"
RECONCILE_TYPE_YEARLY = "yearly"
RECONCILE_TYPE_CUSTOM = "custom_range"

ALLOWED_RECONCILE_TYPES = {
    RECONCILE_TYPE_DAILY,
    RECONCILE_TYPE_MONTHLY,
    RECONCILE_TYPE_YEARLY,
    RECONCILE_TYPE_CUSTOM,
}

ALLOWED_TRANSFORM_FUNCTIONS = {
    "sum_by_status",
    "group_by_merchant",
    "filter_refunds",
    "identity",
}

@dataclass
class ReconcileRequest:
    
    reconcile_type: str
    year_from: int
    year_to: int
    merchant_id: Optional[str] = None
    operator_id: str = ""
    extra_filters: Dict[str, Any] = field(default_factory=dict)

@dataclass
class ReconcileConfig:
    
    config_id: int
    reconcile_type: str
    transform_fn: str
    description: str = ""
    enabled: bool = True

@dataclass
class ReconcileRecord:
    
    order_no: str
    year: int
    table_name: str
    amount: float
    status: str
    merchant_id: str
    created_at: float
    reconcile_flag: bool = False
    diff_amount: float = 0.0

@dataclass
class ReconcileResult:
    
    reconcile_type: str
    year_from: int
    year_to: int
    total_orders: int
    total_amount: float
    reconciled_count: int
    diff_count: int
    diff_amount: float
    records: List[ReconcileRecord] = field(default_factory=list)
    errors: List[str] = field(default_factory=list)
    generated_at: float = field(
        default_factory=lambda: datetime.datetime.now().timestamp()
    )

    def to_dict(self) -> Dict[str, Any]:
        return {
            "reconcile_type": self.reconcile_type,
            "year_from": self.year_from,
            "year_to": self.year_to,
            "total_orders": self.total_orders,
            "total_amount": self.total_amount,
            "reconciled_count": self.reconciled_count,
            "diff_count": self.diff_count,
            "diff_amount": self.diff_amount,
            "errors": self.errors,
            "generated_at": self.generated_at,
        }
