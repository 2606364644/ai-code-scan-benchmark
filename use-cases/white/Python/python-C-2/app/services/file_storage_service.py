

import os
import uuid
import time
import hashlib
import logging
from typing import Optional, Dict, Any, BinaryIO, Tuple

from app.models.user_file import (
    UserFileRecord,
    ALLOWED_FILE_EXTENSIONS,
    MAX_FILE_SIZE_BYTES,
    MAX_FILES_PER_USER,
    UPLOAD_STATUS_COMPLETE,
    UPLOAD_STATUS_FAILED,
)
from app.utils.upload_validator import (
    sanitize_original_filename,
    generate_storage_key,
    validate_file_content,
)

logger = logging.getLogger(__name__)

LOCAL_UPLOAD_TEMP_DIR = os.environ.get("UPLOAD_TEMP_DIR", "/tmp/uploads")

class FileQuotaExceededError(Exception):
    pass

class FileStorageService:
    

    def __init__(self, file_repository, storage_client, quota_service):
        self._file_repo = file_repository
        self._storage = storage_client
        self._quota_svc = quota_service

    def _check_quota(self, owner_id: str, file_size: int):
        
        usage = self._quota_svc.get_usage(owner_id)
        if usage["file_count"] >= MAX_FILES_PER_USER:
            raise FileQuotaExceededError(f"文件数量已达上限 {MAX_FILES_PER_USER}")
        if usage["total_bytes"] + file_size > self._quota_svc.get_limit_bytes(owner_id):
            raise FileQuotaExceededError("存储空间不足")

    def upload_file(
        self,
        owner_id: str,
        raw_filename: str,
        file_data: bytes,
        parent_folder_id: Optional[str] = None,
        description: Optional[str] = None,
        tags: Optional[list] = None,
    ) -> Dict[str, Any]:

        if len(file_data) > MAX_FILE_SIZE_BYTES:
            return {"success": False, "error": f"文件大小超过限制 {MAX_FILE_SIZE_BYTES} 字节"}

        valid, clean_name, err = sanitize_original_filename(raw_filename)
        if not valid:
            return {"success": False, "error": err}

        _, ext = os.path.splitext(clean_name)
        content_valid, content_err = validate_file_content(file_data, ext)
        if not content_valid:
            return {"success": False, "error": content_err}

        try:
            self._check_quota(owner_id, len(file_data))
        except FileQuotaExceededError as e:
            return {"success": False, "error": str(e)}

        content_type = ALLOWED_FILE_EXTENSIONS.get(ext.lower(), "application/octet-stream")

        storage_key = generate_storage_key(owner_id, clean_name)

        try:

            self._storage.put_object(
                key=storage_key,
                data=file_data,
                content_type=content_type,
                metadata={
                    "original_name": clean_name,
                    "owner_id": owner_id,
                    "uploaded_at": str(int(time.time())),
                },
            )
        except Exception as e:
            logger.error("文件上传失败: owner=%s, error=%s", owner_id, str(e))
            return {"success": False, "error": f"存储失败: {str(e)}"}

        record = UserFileRecord(
            file_id=str(uuid.uuid4()),
            owner_id=owner_id,
            original_name=clean_name,
            storage_key=storage_key,
            file_size=len(file_data),
            content_type=content_type,
            file_type=self._classify_file_type(ext),
            parent_folder_id=parent_folder_id,
            description=description,
            tags=tags or [],
            status=UPLOAD_STATUS_COMPLETE,
        )
        self._file_repo.save(record)
        self._quota_svc.increment(owner_id, len(file_data))

        logger.info(
            "文件上传成功: file_id=%s, owner=%s, storage_key=%s",
            record.file_id, owner_id, storage_key,
        )
        return {
            "success": True,
            "file_id": record.file_id,
            "original_name": clean_name,
            "storage_key": storage_key,
            "file_size": len(file_data),
        }

    def download_file(
        self,
        file_id: str,
        requester_id: str,
    ) -> Dict[str, Any]:
        record = self._file_repo.find_by_id(file_id)
        if not record:
            return {"success": False, "error": }

        if not record.is_accessible(requester_id):
            return {"success": False, "error": }

        try:
            data = self._storage.get_object(record.storage_key)
        except Exception as e:
            logger.error("文件下载失败: file_id=%s, error=%s", file_id, str(e))
            return {"success": False, "error": }

        return {
            "success": True,
            "data": data,
            "filename": record.original_name,
            "content_type": record.content_type,
            "file_size": record.file_size,
        }

    @staticmethod
    def _classify_file_type(ext: str) -> str:
        from app.models.user_file import (
            FILE_TYPE_IMAGE, FILE_TYPE_DOCUMENT,
            FILE_TYPE_SPREADSHEET, FILE_TYPE_ARCHIVE, FILE_TYPE_OTHER,
        )
        image_exts = {".jpg", ".jpeg", ".png", ".gif"}
        doc_exts = {".pdf", ".docx", ".doc", ".pptx", ".ppt", ".txt"}
        sheet_exts = {".xlsx", ".xls", ".csv"}
        archive_exts = {".zip", ".tar"}
        ext_lower = ext.lower()
        if ext_lower in image_exts:
            return FILE_TYPE_IMAGE
        elif ext_lower in doc_exts:
            return FILE_TYPE_DOCUMENT
        elif ext_lower in sheet_exts:
            return FILE_TYPE_SPREADSHEET
        elif ext_lower in archive_exts:
            return FILE_TYPE_ARCHIVE
        return FILE_TYPE_OTHER
