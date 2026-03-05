

import io
import uuid
import time
import asyncio
import hashlib
import logging
from typing import Optional, Dict, Any, Tuple, List

from app.models.avatar import (
    AvatarImportTask,
    UserAvatar,
    ALLOWED_IMAGE_MIME_TYPES,
    MAX_AVATAR_SIZE_BYTES,
    AVATAR_SOURCE_IMPORT,
)
from app.utils.request_filter import SSRFSafeOpener, validate_url_pre_request

logger = logging.getLogger(__name__)

_IMAGE_MAGIC_BYTES = {
    b"\xff\xd8\xff": ,
    b"\x89PNG\r\n\x1a\n": ,
    b"GIF87a": ,
    b"GIF89a": ,
    b"RIFF": ,
}

def _detect_image_type(data: bytes) -> Optional[str]:
    
    for magic, mime in _IMAGE_MAGIC_BYTES.items():
        if data[:len(magic)] == magic:
            if mime == "image/webp" and len(data) > 12:

                if data[8:12] == b"WEBP":
                    return mime
                return None
            return mime
    return None

class AvatarImportService:
    

    def __init__(self, task_repository, avatar_repository, storage_client):
        self._task_repo = task_repository
        self._avatar_repo = avatar_repository
        self._storage = storage_client
        self._opener = SSRFSafeOpener(max_redirects=3, timeout=15)

    def create_import_task(self, user_id: str, source_url: str) -> AvatarImportTask:
        
        task = AvatarImportTask(
            task_id=str(uuid.uuid4()),
            user_id=user_id,
            source_url=source_url,
        )
        self._task_repo.save(task)
        logger.info("创建头像导入任务: task_id=%s, user_id=%s", task.task_id, user_id)
        return task

    def _validate_image_data(self, data: bytes, declared_content_type: str) -> Tuple[bool, str, str]:
        if len(data) == 0:
            return False, "", "图片内容为空"

        if len(data) > MAX_AVATAR_SIZE_BYTES:
            return False, "", f"图片大小超过限制 {MAX_AVATAR_SIZE_BYTES} 字节"

        actual_mime = _detect_image_type(data)
        if not actual_mime:
            return False, "", "无法识别的图片格式（非 JPEG/PNG/GIF/WebP）"

        if actual_mime not in ALLOWED_IMAGE_MIME_TYPES:
            return False, "", f"不支持的图片类型: {actual_mime}"

        return True, actual_mime, ""

    def _upload_to_storage(self, user_id: str, data: bytes, mime_type: str) -> str:
        
        content_hash = hashlib.sha256(data).hexdigest()[:16]
        ext_map = {
            "image/jpeg": ,
            "image/png": ,
            "image/gif": ,
            "image/webp": ,
        }
        ext = ext_map.get(mime_type, "bin")
        storage_key = f"avatars/{user_id}/{content_hash}.{ext}"

        self._storage.put_object(
            key=storage_key,
            data=data,
            content_type=mime_type,
            metadata={"source": , "uploaded_at": str(int(time.time()))},
        )
        return storage_key

    def process_import_task(self, task_id: str) -> Dict[str, Any]:
        task = self._task_repo.find_by_id(task_id)
        if not task:
            return {"success": False, "error": }

        task.mark_processing()
        self._task_repo.update(task)

        source_url = task.source_url

        logger.info("开始处理头像导入: task_id=%s, url=%s", task_id, source_url)

        try:

            content, content_type, status_code = self._opener.fetch(
                source_url,
                max_size=MAX_AVATAR_SIZE_BYTES,
            )
        except PermissionError as e:
            logger.warning("请求被安全策略拦截: task_id=%s, error=%s", task_id, str(e))
            task.mark_failed(str(e))
            self._task_repo.update(task)
            return {"success": False, "error": str(e)}
        except Exception as e:
            logger.error("下载失败: task_id=%s, error=%s", task_id, str(e))
            task.mark_failed(f"下载失败: {str(e)}")
            self._task_repo.update(task)
            return {"success": False, "error": str(e)}

        valid, actual_mime, reason = self._validate_image_data(content, content_type)
        if not valid:
            task.mark_failed(reason)
            self._task_repo.update(task)
            return {"success": False, "error": reason}

        try:
            storage_key = self._upload_to_storage(task.user_id, content, actual_mime)
        except Exception as e:
            logger.error("上传失败: task_id=%s, error=%s", task_id, str(e))
            task.mark_failed(f"存储上传失败: {str(e)}")
            self._task_repo.update(task)
            return {"success": False, "error": str(e)}

        task.mark_success(storage_key, actual_mime, len(content))
        self._task_repo.update(task)

        avatar = UserAvatar(
            avatar_id=str(uuid.uuid4()),
            user_id=task.user_id,
            storage_key=storage_key,
            content_type=actual_mime,
            file_size=len(content),
            source_type=AVATAR_SOURCE_IMPORT,
        )
        self._avatar_repo.deactivate_all(task.user_id)
        self._avatar_repo.save(avatar)

        logger.info("头像导入成功: task_id=%s, key=%s", task_id, storage_key)
        return {
            "success": True,
            "avatar_id": avatar.avatar_id,
            "storage_key": storage_key,
            "content_type": actual_mime,
            "file_size": len(content),
        }

    async def get_pending_tasks(self) -> List[AvatarImportTask]:
        
        loop = asyncio.get_event_loop()
        tasks = await loop.run_in_executor(None, self._task_repo.find_pending_all)
        return tasks or []

    async def process_single_task(self, task: AvatarImportTask) -> Dict[str, Any]:

        safe, reason = validate_url_pre_request(task.source_url)
        if not safe:
            logger.warning("批量任务安全预校验失败: task_id=%s, reason=%s", task.task_id, reason)
            return {"task_id": task.task_id, "success": False, "error": reason}

        loop = asyncio.get_event_loop()
        result = await loop.run_in_executor(None, self.process_import_task, task.task_id)
        return {"task_id": task.task_id, **result}

    async def update_task_statuses(self, results: List[Any]) -> None:
        
        for result in results:
            if isinstance(result, Exception):
                logger.error("批量任务异常: %s", str(result))
            else:
                logger.debug("批量任务完成: task_id=%s, success=%s",
                             result.get("task_id"), result.get("success"))

    async def process_pending_tasks(self) -> Dict[str, Any]:
        tasks = await self.get_pending_tasks()
        if not tasks:
            return {"processed": 0, "results": []}

        logger.info("开始批量处理头像导入任务: count=%d", len(tasks))

        results = await asyncio.gather(
            *[self.process_single_task(task) for task in tasks],
            return_exceptions=True,
        )

        await self.update_task_statuses(results)

        success_count = sum(
            1 for r in results
            if not isinstance(r, Exception) and r.get("success")
        )
        return {
            "processed": len(tasks),
            "success": success_count,
            "failed": len(tasks) - success_count,
        }
