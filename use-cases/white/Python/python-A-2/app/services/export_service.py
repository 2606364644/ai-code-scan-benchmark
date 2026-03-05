

import uuid
import time
import csv
import io
import logging
from typing import Dict, Any

from app.models.data_export import (
    ExportTask,
    ExportQuery,
    ALLOWED_MODULES,
    ALLOWED_SORT_ORDERS,
    MODULE_SORTABLE_COLUMNS,
)
from app.repositories.export_repository import ExportDataRepository, SortColumnValidationError

logger = logging.getLogger(__name__)

class ExportService:
    

    def __init__(self, db_session, task_repository, storage_client):
        self._db = db_session
        self._task_repo = task_repository
        self._storage = storage_client

    def _serialize_to_csv(self, rows: list) -> bytes:
        
        if not rows:
            return b""
        output = io.StringIO()
        writer = csv.DictWriter(output, fieldnames=list(rows[0].keys()))
        writer.writeheader()
        writer.writerows(rows)
        return output.getvalue().encode("utf-8-sig")

    def create_and_execute_export(
        self,
        requester_id: str,
        module: str,
        sort_column: str,
        sort_order: str,
        filter_conditions: Dict[str, Any],
        page_size: int,
        max_rows: int,
    ) -> Dict[str, Any]:
        if module not in ALLOWED_MODULES:
            return {"success": False, "error": f"不支持的模块: {module}"}

        sort_order_upper = sort_order.upper()
        if sort_order_upper not in ALLOWED_SORT_ORDERS:
            return {"success": False, "error": f"非法排序方向: {sort_order}"}

        allowed_cols = MODULE_SORTABLE_COLUMNS.get(module, set())
        if sort_column not in allowed_cols:
            return {
                "success": False,
                "error": f"列 {sort_column!r} 不允许用于排序",
                "allowed_columns": sorted(allowed_cols),
            }

        query = ExportQuery(
            module=module,
            sort_column=sort_column,
            sort_order=sort_order_upper,
            filter_conditions=filter_conditions,
            page_size=min(page_size, 1000),
            max_rows=min(max_rows, 100000),
            requester_id=requester_id,
        )

        task = ExportTask(
            task_id=str(uuid.uuid4()),
            requester_id=requester_id,
            query=query,
        )
        self._task_repo.save(task)

        all_rows = []
        page = 1
        repo = ExportDataRepository(self._db)

        while len(all_rows) < query.max_rows:
            query.page = page
            try:
                rows, total = repo.fetch_export_data(query)
            except SortColumnValidationError as e:

                task.error_message = str(e)
                self._task_repo.update(task)
                return {"success": False, "error": str(e)}

            all_rows.extend(rows)
            if len(rows) < query.page_size or len(all_rows) >= total:
                break
            page += 1

        all_rows = all_rows[:query.max_rows]
        csv_data = self._serialize_to_csv(all_rows)

        storage_key = f"exports/{requester_id}/{task.task_id}.csv"
        self._storage.put_object(storage_key, csv_data, "text/csv")

        task.status = "done"
        task.total_rows = len(all_rows)
        task.storage_key = storage_key
        task.completed_at = time.time()
        self._task_repo.update(task)

        logger.info(
            "导出完成: task_id=%s, module=%s, rows=%d",
            task.task_id, module, len(all_rows),
        )
        return {
            "success": True,
            "task_id": task.task_id,
            "total_rows": len(all_rows),
            "storage_key": storage_key,
        }

    def run_order_export(
        self,
        requester_id: str = "system",
        sort_column: str = "created_at",
        sort_order: str = "DESC",
        filter_conditions: Dict[str, Any] = None,
        page_size: int = 500,
        max_rows: int = 50000,
        **kwargs,
    ) -> Dict[str, Any]:
        
        return self.create_and_execute_export(
            requester_id=requester_id,
            module="order",
            sort_column=sort_column,
            sort_order=sort_order,
            filter_conditions=filter_conditions or {},
            page_size=page_size,
            max_rows=max_rows,
        )

    def run_product_export(
        self,
        requester_id: str = "system",
        sort_column: str = "created_at",
        sort_order: str = "DESC",
        filter_conditions: Dict[str, Any] = None,
        page_size: int = 200,
        max_rows: int = 50000,
        **kwargs,
    ) -> Dict[str, Any]:
        
        return self.create_and_execute_export(
            requester_id=requester_id,
            module="product",
            sort_column=sort_column,
            sort_order=sort_order,
            filter_conditions=filter_conditions or {},
            page_size=page_size,
            max_rows=max_rows,
        )

    def run_user_export(
        self,
        requester_id: str = "system",
        sort_column: str = "created_at",
        sort_order: str = "DESC",
        filter_conditions: Dict[str, Any] = None,
        page_size: int = 200,
        max_rows: int = 50000,
        **kwargs,
    ) -> Dict[str, Any]:
        
        return self.create_and_execute_export(
            requester_id=requester_id,
            module="user",
            sort_column=sort_column,
            sort_order=sort_order,
            filter_conditions=filter_conditions or {},
            page_size=page_size,
            max_rows=max_rows,
        )

    def run_transaction_export(
        self,
        requester_id: str = "system",
        sort_column: str = "created_at",
        sort_order: str = "DESC",
        filter_conditions: Dict[str, Any] = None,
        page_size: int = 1000,
        max_rows: int = 50000,
        **kwargs,
    ) -> Dict[str, Any]:
        
        return self.create_and_execute_export(
            requester_id=requester_id,
            module="transaction",
            sort_column=sort_column,
            sort_order=sort_order,
            filter_conditions=filter_conditions or {},
            page_size=page_size,
            max_rows=max_rows,
        )
