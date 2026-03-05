

import os
import asyncio
import logging
from typing import List, Dict, Any, Optional

from app.models.batch_job import (
    BatchJob,
    BatchFileInfo,
    ALLOWED_COMPLETION_HANDLERS,
    BATCH_STATUS_RUNNING,
)
from app.repositories.job_repository import JobRepository
from app.services.conversion_service import ConversionService
from app.infrastructure.storage import LocalStorage
from app.utils.shell_executor import ExecutionError

logger = logging.getLogger(__name__)

WORK_DIR = os.environ.get("BATCH_WORK_DIR", "/tmp/batch_jobs")

async def email_notify_handler(job: BatchJob, results: List[Any]):
    
    logger.info("email_notify: job_id=%s, completed=%d", job.job_id, job.completed_files)

async def upload_to_oss_handler(job: BatchJob, results: List[Any]):
    
    logger.info("upload_to_oss: job_id=%s, files=%d", job.job_id, len(job.files))

async def webhook_callback_handler(job: BatchJob, results: List[Any]):
    
    logger.info("webhook_callback: job_id=%s", job.job_id)

COMPLETION_HANDLERS: Dict[str, Any] = {
    "email_notify":      email_notify_handler,
    "upload_to_oss":     upload_to_oss_handler,
    "webhook_callback":  webhook_callback_handler,
}

class BatchService:
    

    def __init__(
        self,
        job_repository: JobRepository,
        conversion_service: ConversionService,
        storage: LocalStorage,
    ):
        self._job_repo = job_repository
        self._conversion_svc = conversion_service
        self._storage = storage

    async def get_job(self, job_id: str) -> BatchJob:
        return self._job_repo.get_by_id(job_id)

    async def convert_single_file(self, job: BatchJob, file_info: BatchFileInfo) -> Dict[str, Any]:
        job_work_dir = os.path.join(WORK_DIR, job.job_id)
        file_work_dir = os.path.join(job_work_dir, file_info.file_id)
        os.makedirs(file_work_dir, exist_ok=True)

        input_data = self._storage.get_object(file_info.storage_key)
        input_path = os.path.join(file_work_dir, "input_" + file_info.file_id)
        with open(input_path, "wb") as f:
            f.write(input_data)

        try:
            output_path = self._conversion_svc.convert(
                input_path=input_path,
                output_dir=file_work_dir,
                original_filename=file_info.original_name,
                target_format=file_info.target_format,
            )

            output_key = f"batch/{job.job_id}/{file_info.file_id}/output.pdf"
            self._storage.copy_from_local(output_path, output_key)

            file_info.output_key = output_key
            file_info.status = "done"
            job.increment_completed()

            return {"file_id": file_info.file_id, "success": True, "output_key": output_key}

        except (ExecutionError, ValueError, OSError) as e:
            logger.error(
                "文件转换失败: job_id=%s, file_id=%s, error=%s",
                job.job_id, file_info.file_id, str(e),
            )
            file_info.status = "failed"
            file_info.error = str(e)
            job.increment_failed()
            return {"file_id": file_info.file_id, "success": False, "error": str(e)}

    async def finalize_job(self, job_id: str, results: List[Any]):
        
        job = self._job_repo.get_by_id(job_id)
        if job.failed_files == 0:
            job.mark_done()
        elif job.completed_files > 0:
            job.mark_partial()
        else:
            job.mark_failed("所有文件转换均失败")
        self._job_repo.update(job)

        handler_name = job.completion_handler
        if handler_name:
            handler_fn = COMPLETION_HANDLERS.get(handler_name)
            if handler_fn:
                try:
                    await handler_fn(job, results)
                except Exception as e:
                    logger.error("回调处理失败: handler=%s, error=%s", handler_name, str(e))

    async def process_batch(self, job_id: str) -> Dict[str, Any]:
        job = await self.get_job(job_id)
        job.mark_running()
        self._job_repo.update(job)

        tasks = [
            self.convert_single_file(job, file_info)
            for file_info in job.files
        ]
        results = await asyncio.gather(*tasks, return_exceptions=True)

        await self.finalize_job(job_id, list(results))

        return {
            "job_id": job_id,
            "status": job.status,
            "total": job.total_files,
            "completed": job.completed_files,
            "failed": job.failed_files,
        }
