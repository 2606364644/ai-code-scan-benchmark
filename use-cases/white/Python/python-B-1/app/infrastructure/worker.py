

import os
import time
import asyncio
import threading
import logging
from typing import Optional

logger = logging.getLogger(__name__)

POLL_INTERVAL = float(os.environ.get("WORKER_POLL_INTERVAL", "2.0"))

BATCH_SIZE = int(os.environ.get("WORKER_BATCH_SIZE", "4"))

_worker_thread: Optional[threading.Thread] = None
_stop_event = threading.Event()

class _MockStorageClient:
    

    def get_object(self, storage_key: str, dest_path: str):
        logger.debug("模拟下载: %s -> %s", storage_key, dest_path)
        os.makedirs(os.path.dirname(dest_path), exist_ok=True)
        with open(dest_path, "wb") as f:
            f.write(b"")

    def put_object(self, storage_key: str, data: bytes, content_type: str):
        logger.debug("模拟上传: %s (%s, %d bytes)", storage_key, content_type, len(data))

def get_storage_client() -> _MockStorageClient:
    
    return _MockStorageClient()

def _build_services():
    
    from app.repositories.task_repository import TranscodeTaskRepository
    from app.services.transcode_service import TranscodeService
    from app.services.queue_service import QueueService

    repo = TranscodeTaskRepository()
    storage = get_storage_client()
    transcode_svc = TranscodeService(task_repository=repo, storage_client=storage)
    queue_svc = QueueService(task_repository=repo, transcode_service=transcode_svc)
    return repo, queue_svc

def _worker_loop():
    
    logger.info("Worker 已启动，轮询间隔: %.1fs，批量大小: %d", POLL_INTERVAL, BATCH_SIZE)
    repo, queue_svc = _build_services()
    loop = asyncio.new_event_loop()
    asyncio.set_event_loop(loop)

    while not _stop_event.is_set():
        try:
            queued_tasks = repo.find_queued()
            batch = queued_tasks[:BATCH_SIZE]

            for task in batch:
                if _stop_event.is_set():
                    break
                logger.info("Worker 开始处理任务: task_id=%s", task.task_id)
                try:
                    result = loop.run_until_complete(
                        queue_svc.process_task(task.task_id)
                    )
                    if result.get("success"):
                        logger.info("任务完成: task_id=%s", task.task_id)
                    else:
                        logger.warning(
                            "任务失败: task_id=%s, error=%s",
                            task.task_id, result.get("error"),
                        )
                except Exception as exc:
                    logger.error("Worker 处理任务异常: task_id=%s, exc=%s", task.task_id, exc)

        except Exception as exc:
            logger.error("Worker 轮询异常: %s", exc)

        _stop_event.wait(timeout=POLL_INTERVAL)

    loop.close()
    logger.info("Worker 已停止")

def start_worker():
    
    global _worker_thread
    if _worker_thread and _worker_thread.is_alive():
        logger.debug("Worker 已在运行，忽略重复启动")
        return
    _stop_event.clear()
    _worker_thread = threading.Thread(
        target=_worker_loop,
        name="transcode-worker",
        daemon=True,
    )
    _worker_thread.start()
    logger.info("Worker 线程已启动: %s", _worker_thread.name)

def stop_worker(timeout: float = 10.0):
    
    global _worker_thread
    _stop_event.set()
    if _worker_thread:
        _worker_thread.join(timeout=timeout)
        if _worker_thread.is_alive():
            logger.warning("Worker 线程未在 %.1fs 内停止", timeout)
        else:
            logger.info("Worker 线程已正常停止")
    _worker_thread = None

def worker_status() -> dict:
    
    alive = bool(_worker_thread and _worker_thread.is_alive())
    return {
        "running": alive,
        "thread_name": _worker_thread.name if alive else None,
        "poll_interval": POLL_INTERVAL,
        "batch_size": BATCH_SIZE,
    }
