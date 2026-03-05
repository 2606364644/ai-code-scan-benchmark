

import logging
from typing import Optional, List, Dict

from app.models.import_task import ImportTask, TASK_STATUS_QUEUED, TASK_STATUS_PROCESSING

logger = logging.getLogger(__name__)

class TaskRepository:
    

    def __init__(self):
        self._store: Dict[str, ImportTask] = {}
        self._user_index: Dict[str, List[str]] = {}

    def save(self, task: ImportTask) -> ImportTask:
        
        self._store[task.task_id] = task
        if task.user_id not in self._user_index:
            self._user_index[task.user_id] = []
        if task.task_id not in self._user_index[task.user_id]:
            self._user_index[task.user_id].append(task.task_id)
        logger.debug("保存导入任务: task_id=%s, user_id=%s", task.task_id, task.user_id)
        return task

    def find_by_id(self, task_id: str) -> Optional[ImportTask]:
        
        return self._store.get(task_id)

    def update(self, task: ImportTask) -> ImportTask:
        
        if task.task_id not in self._store:
            raise ValueError(f"任务不存在: {task.task_id}")
        self._store[task.task_id] = task
        return task

    def find_pending(self, limit: int = 50) -> List[ImportTask]:
        
        pending = [
            t for t in self._store.values()
            if t.status == TASK_STATUS_QUEUED
        ]
        pending.sort(key=lambda t: (-t.priority, t.created_at))
        return pending[:limit]

    def find_by_user(self, user_id: str, limit: int = 20) -> List[ImportTask]:
        
        task_ids = self._user_index.get(user_id, [])
        tasks = [self._store[tid] for tid in task_ids if tid in self._store]
        tasks.sort(key=lambda t: t.created_at, reverse=True)
        return tasks[:limit]

    def count_processing(self) -> int:
        
        return sum(1 for t in self._store.values() if t.status == TASK_STATUS_PROCESSING)

    def count_pending_by_user(self, user_id: str) -> int:
        
        task_ids = self._user_index.get(user_id, [])
        return sum(
            1 for tid in task_ids
            if tid in self._store and self._store[tid].status == TASK_STATUS_QUEUED
        )

    def delete(self, task_id: str) -> bool:
        task = self._store.pop(task_id, None)
        if task:
            user_tasks = self._user_index.get(task.user_id, [])
            if task_id in user_tasks:
                user_tasks.remove(task_id)
            return True
        return False
