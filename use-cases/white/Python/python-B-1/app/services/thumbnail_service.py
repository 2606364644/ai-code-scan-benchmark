

import re
import os
import asyncio
import subprocess
import logging
from typing import List, Optional, Tuple

from app.utils.path_utils import (
    get_thumbnail_dir,
    get_thumbnail_path,
    ensure_dir,
)

logger = logging.getLogger(__name__)

FFMPEG_BIN = os.environ.get("FFMPEG_BIN", "/usr/bin/ffmpeg")

MAX_THUMBNAILS = 10

_TIMESTAMP_PATTERN = re.compile(r'^\d+(\.\d+)?$')

def _validate_timestamp(ts: float) -> str:
    ts_str = f"{ts:.3f}"
    if not _TIMESTAMP_PATTERN.match(ts_str):
        raise ValueError(f"时间戳格式不合法: {ts_str!r}")
    return ts_str

async def _run_ffmpeg_async(cmd: List[str]) -> bool:
    
    logger.debug("缩略图提取命令: %s", " ".join(cmd))
    loop = asyncio.get_event_loop()
    try:
        result = await loop.run_in_executor(
            None,
            lambda: subprocess.run(
                cmd,
                shell=False,
                capture_output=True,
                timeout=60,
            ),
        )
        if result.returncode != 0:
            logger.error(
                "FFmpeg 帧提取失败: returncode=%d, stderr=%s",
                result.returncode,
                result.stderr.decode("utf-8", errors="replace"),
            )
            return False
        return True
    except subprocess.TimeoutExpired:
        logger.error("FFmpeg 帧提取超时")
        return False

class ThumbnailService:
    

    async def generate_thumbnails(
        self,
        task_id: str,
        input_path: str,
        duration: float,
        count: int = 5,
    ) -> List[str]:
        safe_count = min(max(1, count), MAX_THUMBNAILS)
        timestamps = await self.calculate_timestamps(duration, safe_count)
        ensure_dir(get_thumbnail_dir(task_id))

        results = await asyncio.gather(*[
            self.extract_frame(task_id, input_path, ts, idx)
            for idx, ts in enumerate(timestamps)
        ])

        saved = await self.save_thumbnails(task_id, list(results))
        return saved

    async def calculate_timestamps(
        self,
        duration: float,
        count: int,
    ) -> List[float]:
        if duration <= 0:
            return []

        margin = duration * 0.05
        effective = duration - 2 * margin
        if effective <= 0:
            return [duration / 2]
        step = effective / max(count - 1, 1)
        return [round(margin + step * i, 3) for i in range(count)]

    async def extract_frame(
        self,
        task_id: str,
        input_path: str,
        timestamp: float,
        index: int,
    ) -> Optional[str]:
        ts_str = _validate_timestamp(timestamp)
        output_path = get_thumbnail_path(task_id, index)

        cmd = [
            FFMPEG_BIN,
            "-y",
            "-hide_banner",
            "-loglevel", "warning",
            "-ss", ts_str,
            "-i", input_path,
            "-frames:v", "1",
            "-q:v", "2",
            output_path,
        ]

        success = await _run_ffmpeg_async(cmd)
        return output_path if success else None

    async def save_thumbnails(
        self,
        task_id: str,
        results: List[Optional[str]],
    ) -> List[str]:
        
        saved = [path for path in results if path and os.path.exists(path)]
        logger.info(
            "缩略图生成完成: task_id=%s, 成功=%d/%d",
            task_id, len(saved), len(results),
        )
        return saved

    async def get_thumbnail_urls(
        self,
        task_id: str,
        base_url: str,
    ) -> List[str]:
        
        thumb_dir = get_thumbnail_dir(task_id)
        if not os.path.isdir(thumb_dir):
            return []
        files = sorted(
            f for f in os.listdir(thumb_dir)
            if re.match(r'^thumb_\d{4}\.jpg$', f)
        )
        return [f"{base_url.rstrip('/')}/{task_id}/{f}" for f in files]
