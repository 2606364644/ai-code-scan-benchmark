

import logging
import time
from typing import List, Optional, Dict, Any

from sqlalchemy.orm import Session
from sqlalchemy import text

from app.models.export_task import (
    ExportTaskRecord,
    TASK_STATUS_PENDING,
    TASK_STATUS_RUNNING,
    TASK_STATUS_DONE,
    TASK_STATUS_FAILED,
    TERMINAL_STATUSES,
)

logger = logging.getLogger(__name__)

_TABLE = "t_export_task"

class ExportTaskRepository:
    

    def __init__(self, db_session: Optional[Session] = None):
        self._session = db_session

    def _get_session(self) -> Session:
        if self._session is None:
            from app.infrastructure.db import get_db_session
            self._session = get_db_session()
        return self._session

    def save(self, task: ExportTaskRecord) -> None:
        
        sql = text(f"""
            INSERT INTO {_TABLE}
                (task_id, requester_id, module, sort_column, sort_order,
                 export_format, status, priority, schedule_id, created_at)
            VALUES
                (:task_id, :requester_id, :module, :sort_column, :sort_order,
                 :export_format, :status, :priority, :schedule_id, :created_at)
        """)
        self._get_session().execute(sql, {
            "task_id": task.task_id,
            "requester_id": task.requester_id,
            "module": task.module,
            "sort_column": task.sort_column,
            "sort_order": task.sort_order,
            "export_format": task.export_format,
            "status": task.status,
            "priority": task.priority,
            "schedule_id": task.schedule_id,
            "created_at": task.created_at,
        })
        logger.debug("任务记录已保存: task_id=%s", task.task_id)

    def update(self, task: ExportTaskRecord) -> None:
        
        sql = text(f"""
            UPDATE {_TABLE}
            SET status = :status,
                processed_rows = :processed_rows,
                total_rows = :total_rows,
                storage_key = :storage_key,
                error_message = :error_message,
                started_at = :started_at,
                completed_at = :completed_at,
                notified_at = :notified_at
            WHERE task_id = :task_id
        """)
        self._get_session().execute(sql, {
            "status": task.status,
            "processed_rows": task.processed_rows,
            "total_rows": task.total_rows,
            "storage_key": task.storage_key,
            "error_message": task.error_message,
            "started_at": task.started_at,
            "completed_at": task.completed_at,
            "notified_at": task.notified_at,
            "task_id": task.task_id,
        })

    def find_by_id(self, task_id: str) -> Optional[ExportTaskRecord]:
        
        sql = text(f"SELECT * FROM {_TABLE} WHERE task_id = :task_id")
        row = self._get_session().execute(sql, {"task_id": task_id}).fetchone()
        if row is None:
            return None
        return self._row_to_record(dict(row._mapping))

    def find_by_requester(
        self,
        requester_id: str,
        limit: int = 20,
        offset: int = 0,
    ) -> List[ExportTaskRecord]:
        
        sql = text(f"""
            SELECT * FROM {_TABLE}
            WHERE requester_id = :requester_id
            ORDER BY created_at DESC
            LIMIT :limit OFFSET :offset
        """)
        rows = self._get_session().execute(sql, {
            "requester_id": requester_id,
            "limit": limit,
            "offset": offset,
        }).fetchall()
        return [self._row_to_record(dict(r._mapping)) for r in rows]

    def find_pending_tasks(self, limit: int = 50) -> List[ExportTaskRecord]:
        
        sql = text(f"""
            SELECT * FROM {_TABLE}
            WHERE status = :status
            ORDER BY priority DESC, created_at ASC
            LIMIT :limit
        """)
        rows = self._get_session().execute(sql, {
            "status": TASK_STATUS_PENDING,
            "limit": limit,
        }).fetchall()
        return [self._row_to_record(dict(r._mapping)) for r in rows]

    def count_by_requester(self, requester_id: str) -> int:
        
        sql = text(f"""
            SELECT COUNT(*) FROM {_TABLE}
            WHERE requester_id = :requester_id
        """)
        return self._get_session().execute(sql, {"requester_id": requester_id}).scalar() or 0

    def count_active_tasks(self) -> int:
        
        sql = text(f"""
            SELECT COUNT(*) FROM {_TABLE}
            WHERE status NOT IN ('done', 'failed', 'cancelled', 'notified')
        """)
        return self._get_session().execute(sql).scalar() or 0

    def cancel_task(self, task_id: str, reason: str = "") -> bool:
        
        sql = text(f"""
            UPDATE {_TABLE}
            SET status = 'cancelled', error_message = :reason, completed_at = :now
            WHERE task_id = :task_id AND status NOT IN ('done', 'failed', 'cancelled')
        """)
        result = self._get_session().execute(sql, {
            "task_id": task_id,
            "reason": reason,
            "now": time.time(),
        })
        return (result.rowcount or 0) > 0

    @staticmethod
    def _row_to_record(row: Dict[str, Any]) -> ExportTaskRecord:
        return ExportTaskRecord(
            task_id=row.get("task_id", ""),
            requester_id=row.get("requester_id", ""),
            module=row.get("module", ""),
            sort_column=row.get("sort_column", "id"),
            sort_order=row.get("sort_order", "DESC"),
            export_format=row.get("export_format", "csv"),
            status=row.get("status", TASK_STATUS_PENDING),
            priority=row.get("priority", 5),
            total_rows=row.get("total_rows"),
            processed_rows=row.get("processed_rows", 0),
            storage_key=row.get("storage_key"),
            error_message=row.get("error_message"),
            schedule_id=row.get("schedule_id"),
            created_at=row.get("created_at", time.time()),
            started_at=row.get("started_at"),
            completed_at=row.get("completed_at"),
            notified_at=row.get("notified_at"),
        )
