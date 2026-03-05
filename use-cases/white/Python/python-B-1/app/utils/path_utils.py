

import os
import re
import uuid
import logging
from typing import Optional

logger = logging.getLogger(__name__)

_WORK_ROOT = os.environ.get("TRANSCODE_WORK_DIR", "/tmp/transcode")
_THUMBNAIL_ROOT = os.environ.get("THUMBNAIL_DIR", "/tmp/thumbnails")

_SAFE_ID_PATTERN = re.compile(r'^[a-zA-Z0-9\-_]{8,64}$')

def _assert_safe_id(id_value: str, label: str = "ID") -> str:
    
    if not _SAFE_ID_PATTERN.match(id_value):
        raise ValueError(f"非法的 {label} 格式: {id_value!r}")
    return id_value

def get_task_work_dir(task_id: str) -> str:
    _assert_safe_id(task_id, "task_id")
    return os.path.join(_WORK_ROOT, task_id)

def get_input_path(task_id: str, extension: str = "") -> str:
    
    work_dir = get_task_work_dir(task_id)
    ext = extension.lstrip(".").lower() if extension else ""
    filename = f"input.{ext}" if ext else "input"
    return os.path.join(work_dir, filename)

def get_output_path(task_id: str, extension: str) -> str:
    
    work_dir = get_task_work_dir(task_id)
    ext = extension.lstrip(".").lower()
    if not re.match(r'^[a-z0-9]{1,8}$', ext):
        raise ValueError(f"非法的文件扩展名: {ext!r}")
    return os.path.join(work_dir, f"output.{ext}")

def get_thumbnail_dir(task_id: str) -> str:
    
    _assert_safe_id(task_id, "task_id")
    return os.path.join(_THUMBNAIL_ROOT, task_id)

def get_thumbnail_path(task_id: str, index: int) -> str:
    if not isinstance(index, int) or index < 0:
        raise ValueError(f"缩略图序号必须为非负整数: {index!r}")
    thumb_dir = get_thumbnail_dir(task_id)
    return os.path.join(thumb_dir, f"thumb_{index:04d}.jpg")

def ensure_dir(path: str) -> str:
    
    os.makedirs(path, exist_ok=True)
    return path

def safe_join(base: str, *parts: str) -> str:
    joined = os.path.realpath(os.path.join(base, *parts))
    real_base = os.path.realpath(base)
    if not joined.startswith(real_base + os.sep) and joined != real_base:
        raise ValueError(f"路径越界: {joined!r} 不在 {real_base!r} 下")
    return joined

def generate_unique_filename(extension: str) -> str:
    
    ext = extension.lstrip(".").lower()
    if not re.match(r'^[a-z0-9]{1,8}$', ext):
        raise ValueError(f"非法的文件扩展名: {ext!r}")
    return f"{uuid.uuid4().hex}.{ext}"
