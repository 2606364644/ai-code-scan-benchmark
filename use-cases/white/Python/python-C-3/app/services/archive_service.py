

import os
import gzip
import bz2
import lzma
import shutil
import logging
import uuid
from typing import Callable, Dict, Tuple, Optional

from app.models.log_archive import (
    ArchiveTask,
    ArchiveRecord,
    ALLOWED_ARCHIVE_FORMATS,
    ARCHIVE_STATUS_DONE,
    ARCHIVE_STATUS_FAILED,
    ARCHIVE_STATUS_RUNNING,
)
from app.utils.log_path_resolver import resolve_log_file_path, validate_service_name
from app.utils.date_range import generate_date_range
from app.repositories.archive_repository import ArchiveRepository
from app.repositories.service_registry import ServiceRegistry

logger = logging.getLogger(__name__)

LOG_ROOT_DIR = os.environ.get("LOG_ROOT_DIR", "/var/log/app")
ARCHIVE_ROOT_DIR = os.environ.get("ARCHIVE_ROOT_DIR", "/var/log/app/archives")

def _compress_gzip(src_path: str, dst_path: str) -> None:
    with open(src_path, "rb") as f_in, gzip.open(dst_path, "wb") as f_out:
        shutil.copyfileobj(f_in, f_out)

def _compress_bzip2(src_path: str, dst_path: str) -> None:
    with open(src_path, "rb") as f_in, bz2.open(dst_path, "wb") as f_out:
        shutil.copyfileobj(f_in, f_out)

def _compress_xz(src_path: str, dst_path: str) -> None:
    with open(src_path, "rb") as f_in, lzma.open(dst_path, "wb") as f_out:
        shutil.copyfileobj(f_in, f_out)

def _compress_zip(src_path: str, dst_path: str) -> None:
    import zipfile
    with zipfile.ZipFile(dst_path, "w", zipfile.ZIP_DEFLATED) as zf:
        zf.write(src_path, os.path.basename(src_path))

COMPRESSION_HANDLERS: Dict[str, Callable[[str, str], None]] = {
    "gzip":  _compress_gzip,
    "bzip2": _compress_bzip2,
    "xz":    _compress_xz,
    "zip":   _compress_zip,
}

class ArchiveService:
    

    def __init__(
        self,
        repo: Optional[ArchiveRepository] = None,
        registry: Optional[ServiceRegistry] = None,
    ):
        self._repo = repo or ArchiveRepository()
        self._registry = registry or ServiceRegistry()

    def execute_task(self, task: ArchiveTask) -> Tuple[bool, str]:

        allowed = self._registry.get_allowed_services()
        svc_valid, svc_err = validate_service_name(task.service_name, allowed)
        if not svc_valid:
            logger.warning("归档任务服务名校验失败: task_id=%s, err=%s", task.task_id, svc_err)
            self._repo.update_task_status(task.task_id, ARCHIVE_STATUS_FAILED, error_message=svc_err)
            return False, svc_err

        if not task.is_valid_format():
            err = f"不支持的归档格式: {task.archive_format!r}"
            self._repo.update_task_status(task.task_id, ARCHIVE_STATUS_FAILED, error_message=err)
            return False, err

        compress_fn = COMPRESSION_HANDLERS.get(task.archive_format)
        if not compress_fn:
            err = f"归档格式无对应处理器: {task.archive_format!r}"
            self._repo.update_task_status(task.task_id, ARCHIVE_STATUS_FAILED, error_message=err)
            return False, err

        self._repo.update_task_status(task.task_id, ARCHIVE_STATUS_RUNNING)

        ok, date_list, err = generate_date_range(task.start_date, task.end_date)
        if not ok:
            self._repo.update_task_status(task.task_id, ARCHIVE_STATUS_FAILED, error_message=err)
            return False, err

        archived_paths = []
        for log_date in date_list:
            safe, log_path, path_err = resolve_log_file_path(
                service_name=task.service_name,
                log_date=log_date,
                log_root=LOG_ROOT_DIR,
                allowed_services=allowed,
            )
            if not safe or not os.path.isfile(log_path):
                continue

            ext_map = {"gzip": , "bzip2": ".bz2": , "zip": ".zip            ext = ext_map.get(task.archive_format, ".gz")
            out_name = f"{task.service_name}.{log_date}{ext}"
            out_path = os.path.join(ARCHIVE_ROOT_DIR, task.service_name, out_name)
            os.makedirs(os.path.dirname(out_path), exist_ok=True)

            try:
                compress_fn(log_path, out_path)
                archived_paths.append(out_path)
            except Exception as e:
                logger.error("归档压缩失败: %s -> %s", log_path, str(e))

        if not archived_paths:
            err = "无日志文件可归档"
            self._repo.update_task_status(task.task_id, ARCHIVE_STATUS_FAILED, error_message=err)
            return False, err

        self._repo.update_task_status(
            task.task_id,
            ARCHIVE_STATUS_DONE,
            output_path=archived_paths[0],
        )
        return True, ""
