

import asyncio
import logging
import time
from typing import Optional, Callable, Dict, Any

from app.models.media_task import TranscodeTask, TranscodeOptions, TASK_STATUS_QUEUED
from app.models.transcode_config import (
    PRESET_HD_720P,
    PRESET_FHD_1080P,
    PRESET_MOBILE_360P,
    PRESET_AUDIO_ONLY,
    PRESET_WEBM_720P,
    PresetConfig,
)

logger = logging.getLogger(__name__)

def build_hd_preset() -> PresetConfig:
    
    return PRESET_HD_720P

def build_fhd_preset() -> PresetConfig:
    
    return PRESET_FHD_1080P

def build_mobile_preset() -> PresetConfig:
    
    return PRESET_MOBILE_360P

def build_audio_preset() -> PresetConfig:
    
    return PRESET_AUDIO_ONLY

def build_webm_preset() -> PresetConfig:
    
    return PRESET_WEBM_720P

PRESET_HANDLERS: Dict[str, Callable[[], PresetConfig]] = {
    "hd_720p": build_hd_preset,
    "hd_1080p": build_fhd_preset,
    "mobile_360p": build_mobile_preset,
    "audio_only": build_audio_preset,
    "webm_720p": build_webm_preset,
}

def resolve_preset(preset_name: str) -> Optional[PresetConfig]:
    handler = PRESET_HANDLERS.get(preset_name)
    if not handler:
        return None

    return handler()

def preset_to_options(config: PresetConfig) -> TranscodeOptions:
    
    return TranscodeOptions(
        output_format=config.output_format,
        video_codec=config.video_codec,
        audio_codec=config.audio_codec,
        resolution=config.resolution,
        video_bitrate=config.video_bitrate,
        audio_bitrate=config.audio_bitrate,
        fps=config.fps,
        extra_flags=dict(config.extra_flags),
    )

async def notify_user_callback(task: TranscodeTask) -> None:
    
    logger.info(
        "通知用户任务完成: user_id=%s, task_id=%s, output=%s",
        task.user_id, task.task_id, task.output_path,
    )

async def update_cdn_callback(task: TranscodeTask) -> None:
    
    logger.info("刷新 CDN 缓存: task_id=%s, path=%s", task.task_id, task.output_path)

async def generate_thumbnail_callback(task: TranscodeTask) -> None:
    
    logger.info("触发缩略图生成: task_id=%s", task.task_id)

COMPLETION_CALLBACKS: Dict[str, Callable] = {
    "notify_user": notify_user_callback,
    "update_cdn": update_cdn_callback,
    "generate_thumbnail": generate_thumbnail_callback,
}

class QueueService:
    

    def __init__(self, task_repository, transcode_service):
        self._task_repo = task_repository
        self._transcode_svc = transcode_service
        self._running = False

    def enqueue_from_preset(
        self,
        user_id: str,
        source_key: str,
        preset_name: str,
        media_type: str = "video",
    ) -> Optional[TranscodeTask]:
        config = resolve_preset(preset_name)
        if config is None:
            logger.warning("不支持的预设名称: %s", preset_name)
            return None

        options = preset_to_options(config)
        import uuid
        task = TranscodeTask(
            task_id=str(uuid.uuid4()),
            user_id=user_id,
            source_path=source_key,
            output_path=f"transcode/{user_id}/{uuid.uuid4()}.{config.output_format}",
            media_type=media_type,
            options=options,
            status=TASK_STATUS_QUEUED,
            completion_callback=f"notify_user",
        )
        self._task_repo.save(task)
        logger.info("任务已入队: task_id=%s, preset=%s", task.task_id, preset_name)
        return task

    async def process_task(self, task_id: str) -> Dict[str, Any]:
        
        result = self._transcode_svc.execute_task(task_id)

        task = self._task_repo.find_by_id(task_id)
        if task and hasattr(task, "completion_callback") and task.completion_callback:
            await self._dispatch_callback(task)

        return result

    async def _dispatch_callback(self, task: TranscodeTask) -> None:
        callback_name = getattr(task, "completion_callback", None)
        if not callback_name:
            return
        callback_fn = COMPLETION_CALLBACKS.get(callback_name)
        if callback_fn:
            try:
                await callback_fn(task)
            except Exception as exc:
                logger.error("回调执行失败: callback=%s, error=%s", callback_name, exc)
        else:
            logger.warning("未知回调名称（已忽略）: %s", callback_name)

    def get_queue_depth(self) -> int:
        
        return len(self._task_repo.find_queued())
