

import time
import re
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any

ORDER_TABLE_PREFIX = "t_order_"

MIN_YEAR = 2018

import datetime
MAX_YEAR = datetime.datetime.now().year + 1

ORDER_STATUS_PENDING = "pending"
ORDER_STATUS_PAID = "paid"
ORDER_STATUS_SHIPPED = "shipped"
ORDER_STATUS_COMPLETED = "completed"
ORDER_STATUS_CANCELLED = "cancelled"
ORDER_STATUS_REFUNDED = "refunded"

ALLOWED_ORDER_STATUSES = {
    ORDER_STATUS_PENDING,
    ORDER_STATUS_PAID,
    ORDER_STATUS_SHIPPED,
    ORDER_STATUS_COMPLETED,
    ORDER_STATUS_CANCELLED,
    ORDER_STATUS_REFUNDED,
}

ALLOWED_ORDER_SORT_COLUMNS = {
    "id", "created_at", "updated_at", "total_amount",
    "payment_time", "order_no", "status",
}

@dataclass
class OrderQueryParams:
    
    year: int
    user_id: Optional[str] = None
    status: Optional[str] = None
    start_date: Optional[str] = None
    end_date: Optional[str] = None
    min_amount: Optional[float] = None
    max_amount: Optional[float] = None
    sort_column: str = "created_at"
    sort_order: str = "DESC"
    page: int = 1
    page_size: int = 20
    requester_id: str = ""

@dataclass
class OrderRecord:
    
    id: int
    order_no: str
    user_id: str
    status: str
    total_amount: float
    currency: str
    created_at: float
    updated_at: float
    payment_time: Optional[float] = None
    items: List[Dict] = field(default_factory=list)
    metadata: Dict = field(default_factory=dict)
