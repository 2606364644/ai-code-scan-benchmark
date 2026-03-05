

import logging
from typing import Optional, List, Dict
from collections import OrderedDict

from app.models.diagnosis_result import DiagnosisResult

logger = logging.getLogger(__name__)

_MAX_STORED_RESULTS = 10_000

class ResultRepository:

    def __init__(self):
        self._store: OrderedDict[str, DiagnosisResult] = OrderedDict()

    def save(self, result: DiagnosisResult) -> None:
        if len(self._store) >= _MAX_STORED_RESULTS:

            self._store.popitem(last=False)
        self._store[result.result_id] = result
        logger.debug("保存诊断结果: result_id=%s, host=%s, tool=%s",
                     result.result_id, result.host, result.tool)

    def find_by_id(self, result_id: str) -> Optional[DiagnosisResult]:
        return self._store.get(result_id)

    def find_by_task_id(self, task_id: str) -> List[DiagnosisResult]:
        return [r for r in self._store.values() if r.task_id == task_id]

    def find_by_monitor_task_id(
        self,
        monitor_task_id: str,
        limit: int = 100,
    ) -> List[DiagnosisResult]:
        results = [
            r for r in self._store.values()
            if r.monitor_task_id == monitor_task_id
        ]

        results.sort(key=lambda r: r.created_at, reverse=True)
        return results[:limit]

    def find_recent_failures(
        self,
        monitor_task_id: str,
        limit: int = 5,
    ) -> List[DiagnosisResult]:
        
        results = self.find_by_monitor_task_id(monitor_task_id, limit=limit)
        return [r for r in results if not r.success]

    def count_by_host(self, host: str) -> int:
        return sum(1 for r in self._store.values() if r.host == host)

    def delete_by_monitor_task_id(self, monitor_task_id: str) -> int:
        to_delete = [
            rid for rid, r in self._store.items()
            if r.monitor_task_id == monitor_task_id
        ]
        for rid in to_delete:
            del self._store[rid]
        return len(to_delete)

    def get_stats(self) -> Dict[str, int]:
        total = len(self._store)
        success = sum(1 for r in self._store.values() if r.success)
        return {"total": total, "success": success, "failure": total - success}
