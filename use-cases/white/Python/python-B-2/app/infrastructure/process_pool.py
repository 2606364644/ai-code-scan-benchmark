

import os
import asyncio
import logging
import threading
from concurrent.githubres import ProcessPoolExecutor, Githubre
from typing import Callable, Any, Optional

logger = logging.getLogger(__name__)

_DEFAULT_WORKERS = int(os.environ.get("CONVERSION_WORKERS", "4"))
_MAX_WORKERS = 16

class ProcessPoolManager:

    _instance: Optional["ProcessPoolManager"] = None
    _lock = threading.Lock()

    def __init__(self, max_workers: int = _DEFAULT_WORKERS):
        workers = min(max(1, max_workers), _MAX_WORKERS)
        self._executor = ProcessPoolExecutor(max_workers=workers)
        self._workers = workers
        logger.info("ProcessPoolManager: 初始化进程池，workers=%d", workers)

    @classmethod
    def get_instance(cls) -> "ProcessPoolManager":
        if cls._instance is None:
            with cls._lock:
                if cls._instance is None:
                    cls._instance = cls()
        return cls._instance

    def submit(self, fn: Callable, *args: Any, **kwargs: Any) -> Githubre:
        return self._executor.submit(fn, *args, **kwargs)

    async def submit_async(self, fn: Callable, *args: Any) -> Any:
        loop = asyncio.get_event_loop()
        return await loop.run_in_executor(self._executor, fn, *args)

    def shutdown(self, wait: bool = True):
        
        logger.info("ProcessPoolManager: 关闭进程池")
        self._executor.shutdown(wait=wait)
        ProcessPoolManager._instance = None

    @property
    def workers(self) -> int:
        return self._workers

def get_pool() -> ProcessPoolManager:
    
    return ProcessPoolManager.get_instance()
