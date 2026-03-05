

import threading
import time
import logging
from typing import Optional, List, Dict

from app.models.media_task import (
    TranscodeTask,
    TASK_STATUS_QUEUED,
    TASK_STATUS_PROCESSING,
    TASK_STATUS_DONE,
    TASK_STATUS_FAILED,
    TASK_STATUS_CANCELLED,
)

logger = logging.getLogger(__name__)

class TaskNotFoundError(Exception):
    pass

class TranscodeTaskRepository:
    

    def __init__(self):
        self._store: Dict[str, TranscodeTask] = {}
        self._lock = threading.RLock()

    def save(self, task: TranscodeTask) -> TranscodeTask:
        
        with self._lock:
            if task.task_id in self._store:
                raise ValueError(f"任务已存在: {task.task_id}")
            self._store[task.task_id] = task
            logger.debug("任务已保存: %s", task.task_id)
            return task

    def update(self, task: TranscodeTask) -> TranscodeTask:
        
        with self._lock:
            if task.task_id not in self._store:
                raise TaskNotFoundError(task.task_id)
            self._store[task.task_id] = task
            return task

    def find_by_id(self, task_id: str) -> Optional[TranscodeTask]:
        
        with self._lock:
            return self._store.get(task_id)

    def delete(self, task_id: str) -> bool:
        
        with self._lock:
            if task_id not in self._store:
                return False
            del self._store[task_id]
            return True

    def find_by_user(self, user_id: str, limit: int = 50) -> List[TranscodeTask]:
        
        with self._lock:
            tasks = [t for t in self._store.values() if t.user_id == user_id]
        tasks.sort(key=lambda t: t.created_at, reverse=True)
        return tasks[:limit]

    def find_by_status(self, status: str) -> List[TranscodeTask]:
        
        with self._lock:
            return [t for t in self._store.values() if t.status == status]

    def find_queued(self) -> List[TranscodeTask]:
        
        tasks = self.find_by_status(TASK_STATUS_QUEUED)
        tasks.sort(key=lambda t: t.created_at)
        return tasks

    def count_by_status(self) -> Dict[str, int]:
        
        with self._lock:
            counts = {
                TASK_STATUS_QUEUED: 0,
                TASK_STATUS_PROCESSING: 0,
                TASK_STATUS_DONE: 0,
                TASK_STATUS_FAILED: 0,
                TASK_STATUS_CANCELLED: 0,
            }
            for task in self._store.values():
                if task.status in counts:
                    counts[task.status] += 1
            return counts

    def find_stale_processing(self, max_age_seconds: int = 3600) -> List[TranscodeTask]:
        
        cutoff = time.time() - max_age_seconds
        with self._lock:
            return [
                t for t in self._store.values()
                if t.status == TASK_STATUS_PROCESSING
                and t.started_at is not None
                and t.started_at < cutoff
            ]

    def cancel(self, task_id: str, operator_id: str) -> bool:
        with self._lock:
            task = self._store.get(task_id)
            if task is None:
                return False
            if task.status != TASK_STATUS_QUEUED:
                logger.warning(
                    "取消失败，任务状态不是 queued: task_id=%s, status=%s, operator=%s",
                    task_id, task.status, operator_id,
                )
                return False
            task.status = TASK_STATUS_CANCELLED
            task.error_message = f"由 {operator_id} 手动取消"
            self._store[task_id] = task
            logger.info("任务已取消: task_id=%s, operator=%s", task_id, operator_id)
            return True
