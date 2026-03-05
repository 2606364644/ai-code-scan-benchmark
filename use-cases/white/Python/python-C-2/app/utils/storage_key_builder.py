

import os
import uuid
import logging
from typing import Tuple

logger = logging.getLogger(__name__)

LOCAL_STORAGE_BASE = os.environ.get("LOCAL_STORAGE_BASE", "/var/app/storage")

TEMP_BASE = os.environ.get("UPLOAD_TEMP_DIR", "/tmp/uploads")

def build_object_storage_key(owner_id: str, ext: str) -> str:
    file_uuid = str(uuid.uuid4())
    safe_ext = ext.lower().lstrip(".")
    return f"user-files/{owner_id}/{file_uuid}.{safe_ext}"

def build_local_storage_path(owner_id: str, ext: str) -> Tuple[str, str]:
    file_uuid = str(uuid.uuid4())
    safe_ext = ext.lower().lstrip(".")

    storage_key = f"{owner_id}/{file_uuid}.{safe_ext}"

    safe_relative = storage_key.lstrip("/\\")
    abs_path = os.path.realpath(os.path.join(LOCAL_STORAGE_BASE, safe_relative))

    expected_prefix = os.path.realpath(LOCAL_STORAGE_BASE)
    if not abs_path.startswith(expected_prefix + os.sep):
        logger.error("路径校验失败: abs_path=%s 不在 %s 内", abs_path, expected_prefix)
        raise ValueError("存储路径生成异常")

    return storage_key, abs_path

def build_temp_path(suffix: str = "") -> str:
    file_uuid = str(uuid.uuid4())
    safe_suffix = suffix.lower().lstrip(".")[:10] if suffix else "tmp"
    relative = f"{file_uuid}.{safe_suffix}"
    abs_path = os.path.realpath(os.path.join(TEMP_BASE, relative))

    expected_prefix = os.path.realpath(TEMP_BASE)
    if not abs_path.startswith(expected_prefix + os.sep):
        raise ValueError("临时路径生成异常")

    return abs_path

def resolve_storage_path(storage_key: str, base_dir: str) -> str:

    safe_key = storage_key.lstrip("/\\")
    abs_path = os.path.realpath(os.path.join(base_dir, safe_key))

    expected_prefix = os.path.realpath(base_dir)
    if not abs_path.startswith(expected_prefix + os.sep):
        raise ValueError(f"storage_key 解析越界: {storage_key!r}")

    return abs_path
