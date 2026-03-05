

import asyncio
import logging
import threading
import time
from typing import Dict, Set

logger = logging.getLogger(__name__)

_SCHEDULER_TICK = 10

class DiagnosisScheduler:

    def __init__(self, monitor_repo, monitor_service):
        self._monitor_repo = monitor_repo
        self._monitor_service = monitor_service
        self._running = False
        self._thread: threading.Thread = None
        self._last_run: Dict[str, float] = {}
        self._in_flight: Set[str] = set()

    def start(self) -> None:
        
        if self._running:
            logger.warning("调度器已在运行，忽略重复启动")
            return
        self._running = True
        self._thread = threading.Thread(
            target=self._scheduler_loop,
            daemon=True,
            name="diagnosis-scheduler",
        )
        self._thread.start()
        logger.info("诊断调度器已启动，轮询间隔=%ds", _SCHEDULER_TICK)

    def stop(self) -> None:
        
        self._running = False
        if self._thread and self._thread.is_alive():
            self._thread.join(timeout=_SCHEDULER_TICK * 2)
        logger.info("诊断调度器已停止")

    def _scheduler_loop(self) -> None:
        
        while self._running:
            try:
                self._tick()
            except Exception as exc:
                logger.error("调度器 tick 异常: %s", str(exc), exc_info=True)
            time.sleep(_SCHEDULER_TICK)

    def _tick(self) -> None:
        
        now = time.time()
        active_tasks = self._monitor_repo.find_all_active()

        for task in active_tasks:
            task_id = task.task_id
            last_run = self._last_run.get(task_id, 0.0)
            elapsed = now - last_run

            if elapsed < task.interval_seconds:
                continue

            if task_id in self._in_flight:
                logger.debug("任务 %s 上次执行尚未完成，跳过本轮", task_id)
                continue

            self._last_run[task_id] = now
            self._in_flight.add(task_id)

            thread = threading.Thread(
                target=self._run_task_async,
                args=(task_id,),
                daemon=True,
                name=f"diag-{task_id[:8]}",
            )
            thread.start()

    def _run_task_async(self, task_id: str) -> None:
        
        loop = asyncio.new_event_loop()
        try:
            loop.run_until_complete(
                self._monitor_service.run_scheduled_check(task_id)
            )
        except Exception as exc:
            logger.error("调度执行任务 %s 失败: %s", task_id, str(exc), exc_info=True)
        finally:
            loop.close()
            self._in_flight.discard(task_id)
            logger.debug("调度任务完成: task_id=%s", task_id)

_global_scheduler: DiagnosisScheduler = None

def get_scheduler() -> DiagnosisScheduler:
    return _global_scheduler

def init_scheduler(app, monitor_repo, monitor_service) -> DiagnosisScheduler:
    
    global _global_scheduler
    scheduler = DiagnosisScheduler(monitor_repo, monitor_service)

    @app.teardown_appcontext
    def shutdown_scheduler(error=None):
        if _global_scheduler:
            _global_scheduler.stop()

    scheduler.start()
    _global_scheduler = scheduler
    return scheduler
