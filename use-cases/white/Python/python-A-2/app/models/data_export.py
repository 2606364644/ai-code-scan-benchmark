

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any

EXPORT_STATUS_PENDING = "pending"
EXPORT_STATUS_RUNNING = "running"
EXPORT_STATUS_DONE = "done"
EXPORT_STATUS_FAILED = "failed"

SORT_ORDER_ASC = "ASC"
SORT_ORDER_DESC = "DESC"
ALLOWED_SORT_ORDERS = {SORT_ORDER_ASC, SORT_ORDER_DESC}

MODULE_ORDER = "order"
MODULE_PRODUCT = "product"
MODULE_USER = "user"
MODULE_TRANSACTION = "transaction"

ALLOWED_MODULES = {MODULE_ORDER, MODULE_PRODUCT, MODULE_USER, MODULE_TRANSACTION}

MODULE_SORTABLE_COLUMNS = {
    MODULE_ORDER: {
        "id", "created_at", "updated_at", "total_amount",
        "status", "user_id", "order_no",
    },
    MODULE_PRODUCT: {
        "id", "created_at", "updated_at", "price",
        "stock", "sales_count", "name",
    },
    MODULE_USER: {
        "id", "created_at", "updated_at", "username",
        "email", "last_login_at", "registration_date",
    },
    MODULE_TRANSACTION: {
        "id", "created_at", "amount", "transaction_no",
        "status", "payment_method",
    },
}

@dataclass
class ExportQuery:
    
    module: str
    sort_column: str
    sort_order: str = SORT_ORDER_DESC
    filter_conditions: Dict[str, Any] = field(default_factory=dict)
    page: int = 1
    page_size: int = 100
    max_rows: int = 10000
    requester_id: str = ""
    requested_at: float = field(default_factory=time.time)

@dataclass
class ExportTask:
    
    task_id: str
    requester_id: str
    query: ExportQuery
    status: str = EXPORT_STATUS_PENDING
    total_rows: Optional[int] = None
    storage_key: Optional[str] = None
    error_message: Optional[str] = None
    created_at: float = field(default_factory=time.time)
    completed_at: Optional[float] = None
