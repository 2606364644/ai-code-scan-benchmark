

import time
import logging
import uuid
from typing import List, Optional, Dict

from app.models.log_archive import (
    ArchiveTask,
    ArchiveRecord,
    ArchiveListQuery,
    ARCHIVE_STATUS_PENDING,
    ARCHIVE_STATUS_DONE,
    ARCHIVE_STATUS_FAILED,
)

logger = logging.getLogger(__name__)

class ArchiveRepository:

    _tasks: Dict[str, ArchiveTask] = {}
    _records: Dict[str, ArchiveRecord] = {}

    def save_task(self, task: ArchiveTask) -> bool:
        
        try:
            self._tasks[task.task_id] = task
            logger.debug("归档任务已保存: task_id=%s", task.task_id)
            return True
        except Exception as e:
            logger.error("归档任务保存失败: %s", str(e))
            return False

    def get_task(self, task_id: str) -> Optional[ArchiveTask]:
        
        if not task_id or not isinstance(task_id, str):
            return None
        return self._tasks.get(task_id)

    def update_task_status(
        self,
        task_id: str,
        status: str,
        output_path: Optional[str] = None,
        error_message: Optional[str] = None,
    ) -> bool:
        
        task = self._tasks.get(task_id)
        if not task:
            return False
        task.status = status
        if status == ARCHIVE_STATUS_DONE:
            task.completed_at = time.time()
            task.output_path = output_path
        elif status == ARCHIVE_STATUS_FAILED:
            task.completed_at = time.time()
            task.error_message = error_message
        return True

    def save_record(self, record: ArchiveRecord) -> bool:
        
        try:
            self._records[record.record_id] = record
            return True
        except Exception as e:
            logger.error("归档记录保存失败: %s", str(e))
            return False

    def query_records(self, query: ArchiveListQuery) -> List[ArchiveRecord]:
        results = list(self._records.values())

        if query.service_name:
            results = [r for r in results if r.service_name == query.service_name]

        if query.start_date:
            results = [r for r in results if r.archive_date >= query.start_date]

        if query.end_date:
            results = [r for r in results if r.archive_date <= query.end_date]

        results.sort(key=lambda r: r.created_at, reverse=True)

        page = max(1, query.page)
        page_size = min(100, max(1, query.page_size))
        start = (page - 1) * page_size
        return results[start: start + page_size]

    def count_records(self, query: ArchiveListQuery) -> int:
        
        results = list(self._records.values())
        if query.service_name:
            results = [r for r in results if r.service_name == query.service_name]
        if query.start_date:
            results = [r for r in results if r.archive_date >= query.start_date]
        if query.end_date:
            results = [r for r in results if r.archive_date <= query.end_date]
        return len(results)
