

import os
import asyncio
import io
import zipfile
import logging
from typing import Dict, Any, List, Callable

from app.utils.storage_key_builder import resolve_storage_path, LOCAL_STORAGE_BASE

logger = logging.getLogger(__name__)

_LOCAL_BASE = os.environ.get("LOCAL_STORAGE_BASE", LOCAL_STORAGE_BASE)

def download_from_local(storage_key: str) -> bytes:
    abs_path = resolve_storage_path(storage_key, _LOCAL_BASE)
    if not os.path.isfile(abs_path):
        raise FileNotFoundError(f"本地文件不存在: {storage_key!r}")
    with open(abs_path, "rb") as f:
        return f.read()

def download_from_oss(storage_key: str) -> bytes:
    
    from app.infrastructure.object_storage import ObjectStorageClient
    client = ObjectStorageClient(bucket="oss-bucket")
    return client.get_object(storage_key)

def download_from_s3(storage_key: str) -> bytes:
    
    from app.infrastructure.object_storage import ObjectStorageClient
    client = ObjectStorageClient(bucket="s3-bucket")
    return client.get_object(storage_key)

STORAGE_BACKENDS: Dict[str, Callable[[str], bytes]] = {
    "local": download_from_local,
    "oss":   download_from_oss,
    "s3":    download_from_s3,
}

ALLOWED_STORAGE_TYPES = frozenset(STORAGE_BACKENDS.keys())

class DownloadService:
    

    def __init__(self, file_repository):
        self._file_repo = file_repository

    def download_by_file_id(self, file_id: str, requester_id: str) -> Dict[str, Any]:
        record = self._file_repo.find_by_id(file_id)
        if not record:
            return {"success": False, "error": }
        if not record.is_accessible(requester_id):
            return {"success": False, "error": }

        storage_type = getattr(record, "storage_type", "local")

        if storage_type not in ALLOWED_STORAGE_TYPES:
            logger.error("未知 storage_type: %s, file_id=%s", storage_type, file_id)
            return {"success": False, "error": }

        backend_fn = STORAGE_BACKENDS[storage_type]
        try:
            data = backend_fn(record.storage_key)
        except Exception as e:
            logger.error("下载失败: file_id=%s, error=%s", file_id, str(e))
            return {"success": False, "error": }

        return {
            "success": True,
            "data": data,
            "filename": record.original_name,
            "content_type": record.content_type,
            "file_size": len(data),
        }

    async def get_files_metadata(self, file_ids: List[str]) -> List[Any]:
        

        loop = asyncio.get_event_loop()
        return await loop.run_in_executor(
            None, self._file_repo.find_by_ids, file_ids
        )

    async def fetch_file_content(self, record) -> Dict[str, Any]:
        
        storage_type = getattr(record, "storage_type", "local")
        if storage_type not in ALLOWED_STORAGE_TYPES:
            return {"record": record, "data": None, "error": }
        backend_fn = STORAGE_BACKENDS[storage_type]
        loop = asyncio.get_event_loop()
        try:
            data = await loop.run_in_executor(None, backend_fn, record.storage_key)
            return {"record": record, "data": data, "error": None}
        except Exception as e:
            logger.error("异步获取文件失败: file_id=%s, error=%s", record.file_id, str(e))
            return {"record": record, "data": None, "error": str(e)}

    async def package_as_zip(self, contents: List[Dict[str, Any]]) -> bytes:
        
        buf = io.BytesIO()
        with zipfile.ZipFile(buf, mode="w", compression=zipfile.ZIP_DEFLATED) as zf:
            for item in contents:
                if item["data"] is None:
                    continue
                safe_name = os.path.basename(item["record"].original_name)
                zf.writestr(safe_name, item["data"])
        return buf.getvalue()

    async def create_batch_download(self, file_ids: List[str], user_id: str) -> Dict[str, Any]:
        files = await self.get_files_metadata(file_ids)
        accessible = [f for f in files if f.is_accessible(user_id)]
        if not accessible:
            return {"success": False, "error": }

        download_tasks = [self.fetch_file_content(f) for f in accessible]
        contents = await asyncio.gather(*download_tasks)

        zip_data = await self.package_as_zip(list(contents))
        return {"success": True, "data": zip_data, "file_count": len(accessible)}
