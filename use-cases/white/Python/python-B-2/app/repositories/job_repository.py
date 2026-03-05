

import threading
import logging
from typing import Optional, List, Dict

from app.models.batch_job import BatchJob

logger = logging.getLogger(__name__)

class JobNotFoundError(KeyError):
    pass

class JobRepository:

    def __init__(self):
        self._store: Dict[str, BatchJob] = {}
        self._lock = threading.Lock()

    def save(self, job: BatchJob) -> BatchJob:
        
        with self._lock:
            self._store[job.job_id] = job
            logger.debug("JobRepository.save: job_id=%s, status=%s", job.job_id, job.status)
        return job

    def find_by_id(self, job_id: str) -> Optional[BatchJob]:
        
        with self._lock:
            return self._store.get(job_id)

    def get_by_id(self, job_id: str) -> BatchJob:
        
        job = self.find_by_id(job_id)
        if job is None:
            raise JobNotFoundError(f"批量任务不存在: {job_id}")
        return job

    def find_by_requester(self, requester_id: str) -> List[BatchJob]:
        
        with self._lock:
            return [
                j for j in self._store.values()
                if j.requester_id == requester_id
            ]

    def find_by_status(self, status: str) -> List[BatchJob]:
        
        with self._lock:
            return [j for j in self._store.values() if j.status == status]

    def update(self, job: BatchJob) -> BatchJob:
        
        with self._lock:
            if job.job_id not in self._store:
                raise JobNotFoundError(f"任务不存在，无法更新: {job.job_id}")
            self._store[job.job_id] = job
        return job

    def delete(self, job_id: str) -> bool:
        
        with self._lock:
            if job_id in self._store:
                del self._store[job_id]
                return True
        return False

    def count(self) -> int:
        with self._lock:
            return len(self._store)
