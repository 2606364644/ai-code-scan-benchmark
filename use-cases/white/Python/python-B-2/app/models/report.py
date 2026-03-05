

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any

REPORT_STATUS_PENDING = "pending"
REPORT_STATUS_RENDERING = "rendering"
REPORT_STATUS_CONVERTING = "converting"
REPORT_STATUS_DONE = "done"
REPORT_STATUS_FAILED = "failed"

EXPORT_FORMAT_PDF = "pdf"
EXPORT_FORMAT_XLSX = "xlsx"
EXPORT_FORMAT_CSV = "csv"
EXPORT_FORMAT_HTML = "html"

ALLOWED_EXPORT_FORMATS = {
    EXPORT_FORMAT_PDF,
    EXPORT_FORMAT_XLSX,
    EXPORT_FORMAT_CSV,
    EXPORT_FORMAT_HTML,
}

REPORT_TYPE_SALES = "sales_summary"
REPORT_TYPE_USER = "user_analytics"
REPORT_TYPE_FINANCE = "finance_statement"
REPORT_TYPE_INVENTORY = "inventory_status"

ALLOWED_REPORT_TYPES = {
    REPORT_TYPE_SALES,
    REPORT_TYPE_USER,
    REPORT_TYPE_FINANCE,
    REPORT_TYPE_INVENTORY,
}

@dataclass
class ReportFilter:
    
    start_date: str
    end_date: str
    department_ids: List[str] = field(default_factory=list)
    product_ids: List[str] = field(default_factory=list)
    currency: str = "CNY"
    group_by: str = "day"
    include_deleted: bool = False
    custom_fields: Dict[str, Any] = field(default_factory=dict)

@dataclass
class ReportExportTask:
    
    task_id: str
    requester_id: str
    report_type: str
    export_format: str
    filters: ReportFilter
    status: str = REPORT_STATUS_PENDING
    storage_key: Optional[str] = None
    page_count: Optional[int] = None
    row_count: Optional[int] = None
    file_size_bytes: Optional[int] = None
    error_message: Optional[str] = None
    created_at: float = field(default_factory=time.time)
    started_at: Optional[float] = None
    completed_at: Optional[float] = None

    def mark_rendering(self):
        self.status = REPORT_STATUS_RENDERING
        self.started_at = time.time()

    def mark_converting(self):
        self.status = REPORT_STATUS_CONVERTING

    def mark_done(self, storage_key: str, file_size: int, row_count: int = 0):
        self.status = REPORT_STATUS_DONE
        self.storage_key = storage_key
        self.file_size_bytes = file_size
        self.row_count = row_count
        self.completed_at = time.time()

    def mark_failed(self, error: str):
        self.status = REPORT_STATUS_FAILED
        self.error_message = error
        self.completed_at = time.time()
