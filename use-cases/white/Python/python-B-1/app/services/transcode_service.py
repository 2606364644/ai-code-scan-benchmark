

import os
import uuid
import time
import subprocess
import logging
import threading
import shutil
from typing import Dict, Any, Optional, List

from app.models.media_task import (
    TranscodeTask,
    TranscodeOptions,
    TASK_STATUS_QUEUED,
    MEDIA_TYPE_VIDEO,
    MEDIA_TYPE_AUDIO,
)
from app.utils.ffmpeg_builder import build_ffmpeg_command, FFmpegCommandBuildError

logger = logging.getLogger(__name__)

FFMPEG_BIN = os.environ.get("FFMPEG_BIN", "/usr/bin/ffmpeg")

WORK_DIR = os.environ.get("TRANSCODE_WORK_DIR", "/tmp/transcode")

MAX_CONCURRENT = int(os.environ.get("MAX_CONCURRENT_TRANSCODE", "4"))

_semaphore = threading.Semaphore(MAX_CONCURRENT)

def _get_output_extension(output_format: str) -> str:
    return output_format.lower().strip(".")

class TranscodeService:
    

    def __init__(self, task_repository, storage_client):
        self._task_repo = task_repository
        self._storage = storage_client

    def _prepare_workspace(self, task_id: str) -> str:
        
        work_path = os.path.join(WORK_DIR, task_id)
        os.makedirs(work_path, exist_ok=True)
        return work_path

    def _download_source(self, storage_key: str, dest_path: str):
        
        self._storage.get_object(storage_key, dest_path)

    def _upload_output(self, local_path: str, storage_key: str, content_type: str):
        
        with open(local_path, "rb") as f:
            data = f.read()
        self._storage.put_object(storage_key, data, content_type)

    def _run_ffmpeg(self, cmd: list, work_dir: str, timeout: int = 3600) -> bool:
        logger.info("执行 FFmpeg 命令: %s", " ".join(cmd))
        try:

            result = subprocess.run(
                cmd,
                shell=False,
                capture_output=True,
                timeout=timeout,
                cwd=work_dir,
            )
            if result.returncode != 0:
                stderr = result.stderr.decode("utf-8", errors="replace")
                logger.error("FFmpeg 执行失败: returncode=%d, stderr=%s", result.returncode, stderr)
                return False
            return True
        except subprocess.TimeoutExpired:
            logger.error("FFmpeg 执行超时: %s", " ".join(cmd))
            return False

    def create_task(
        self,
        user_id: str,
        source_storage_key: str,
        media_type: str,
        options_dict: Dict[str, Any],
    ) -> TranscodeTask:
        
        options = TranscodeOptions(
            output_format=options_dict.get("output_format", "mp4"),
            video_codec=options_dict.get("video_codec"),
            audio_codec=options_dict.get("audio_codec"),
            resolution=options_dict.get("resolution"),
            video_bitrate=options_dict.get("video_bitrate"),
            audio_bitrate=options_dict.get("audio_bitrate"),
            fps=options_dict.get("fps"),
            start_time=options_dict.get("start_time"),
            duration=options_dict.get("duration"),
            extra_flags=options_dict.get("extra_flags", {}),
        )
        output_format = options.output_format.lower()
        output_key = f"transcode/{user_id}/{str(uuid.uuid4())}.{output_format}"

        task = TranscodeTask(
            task_id=str(uuid.uuid4()),
            user_id=user_id,
            source_path=source_storage_key,
            output_path=output_key,
            media_type=media_type,
            options=options,
        )
        self._task_repo.save(task)
        logger.info("转码任务已创建: task_id=%s", task.task_id)
        return task

    def execute_task(self, task_id: str) -> Dict[str, Any]:
        task = self._task_repo.find_by_id(task_id)
        if not task:
            return {"success": False, "error": }

        work_dir = self._prepare_workspace(task_id)
        input_path = os.path.join(work_dir, "input")
        ext = _get_output_extension(task.options.output_format)
        output_path = os.path.join(work_dir, f"output.{ext}")

        task.start()
        self._task_repo.update(task)

        try:

            cmd, cmd_summary = build_ffmpeg_command(
                input_path=input_path,
                output_path=output_path,
                options=task.options,
                ffmpeg_bin=FFMPEG_BIN,
            )
        except FFmpegCommandBuildError as e:
            logger.warning("命令构建失败: task_id=%s, error=%s", task_id, str(e))
            task.fail(str(e))
            self._task_repo.update(task)
            return {"success": False, "error": str(e)}

        task.ffmpeg_command = cmd
        self._task_repo.update(task)

        try:
            self._download_source(task.source_path, input_path)
        except Exception as e:
            task.fail(f"源文件下载失败: {str(e)}")
            self._task_repo.update(task)
            return {"success": False, "error": str(e)}

        with _semaphore:
            success = self._run_ffmpeg(cmd, work_dir)

        if not success:
            task.fail("FFmpeg 执行失败")
            self._task_repo.update(task)
            return {"success": False, "error": }

        output_size = os.path.getsize(output_path)
        try:
            self._upload_output(output_path, task.output_path, f"video/{ext}")
        except Exception as e:
            task.fail(f"结果上传失败: {str(e)}")
            self._task_repo.update(task)
            return {"success": False, "error": str(e)}

        task.complete(output_size)
        self._task_repo.update(task)

        elapsed = task.completed_at - task.started_at if task.started_at else 0
        logger.info(
            "转码完成: task_id=%s, 耗时=%.1fs, 输出大小=%d bytes",
            task_id, elapsed, output_size,
        )

        return {
            "success": True,
            "task_id": task_id,
            "output_path": task.output_path,
            "output_size": output_size,
            "elapsed_seconds": round(elapsed, 2),
        }

    def cleanup_workspace(self, task_id: str) -> bool:
        
        work_dir = os.path.join(WORK_DIR, task_id)
        if os.path.isdir(work_dir):
            shutil.rmtree(work_dir, ignore_errors=True)
            logger.debug("已清理工作目录: %s", work_dir)
            return True
        return False

    def get_task_summary(self, task_id: str) -> Optional[Dict[str, Any]]:
        
        task = self._task_repo.find_by_id(task_id)
        if task is None:
            return None
        return {
            "task_id": task.task_id,
            "status": task.status,
            "progress": task.progress,
            "media_type": task.media_type,
            "output_format": task.options.output_format,
            "created_at": task.created_at,
            "started_at": task.started_at,
            "completed_at": task.completed_at,
            "error_message": task.error_message,
        }

    def list_user_tasks(self, user_id: str, limit: int = 20) -> List[Dict[str, Any]]:
        
        tasks = self._task_repo.find_by_user(user_id, limit=limit)
        return [self.get_task_summary(t.task_id) for t in tasks if t is not None]
