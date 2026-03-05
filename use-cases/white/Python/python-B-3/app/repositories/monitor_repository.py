

import logging
from typing import Optional, List, Dict

from app.models.monitor_task import MonitorTask, MONITOR_STATUS_ACTIVE

logger = logging.getLogger(__name__)

class MonitorRepository:
    

    def __init__(self):
        self._store: Dict[str, MonitorTask] = {}

    def save(self, task: MonitorTask) -> None:
        self._store[task.task_id] = task
        logger.debug("保存监控任务: task_id=%s, host=%s", task.task_id, task.host)

    def update(self, task: MonitorTask) -> None:
        if task.task_id not in self._store:
            logger.warning("尝试更新不存在的监控任务: task_id=%s", task.task_id)
            return
        self._store[task.task_id] = task

    def find_by_id(self, task_id: str) -> Optional[MonitorTask]:
        return self._store.get(task_id)

    def find_by_operator(self, operator_id: str) -> List[MonitorTask]:
        return [t for t in self._store.values() if t.operator_id == operator_id]

    def find_all_active(self) -> List[MonitorTask]:
        
        return [t for t in self._store.values() if t.status == MONITOR_STATUS_ACTIVE]

    def find_by_host(self, host: str) -> List[MonitorTask]:
        return [t for t in self._store.values() if t.host == host]

    def delete(self, task_id: str) -> bool:
        if task_id in self._store:
            del self._store[task_id]
            return True
        return False

    def count_active_by_operator(self, operator_id: str) -> int:
        return sum(
            1 for t in self._store.values()
            if t.operator_id == operator_id and t.status == MONITOR_STATUS_ACTIVE
        )

    def get_all(self) -> List[MonitorTask]:
        return list(self._store.values())
