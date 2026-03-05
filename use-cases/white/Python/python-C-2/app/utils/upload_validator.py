

import os
import re
import uuid
import hashlib
import logging
from typing import Tuple, Optional

from app.models.user_file import ALLOWED_FILE_EXTENSIONS

logger = logging.getLogger(__name__)

_SAFE_NAME_PATTERN = re.compile(r'[^a-zA-Z0-9_\-. ]')

MAX_FILENAME_LEN = 200

def sanitize_original_filename(raw_name: str) -> Tuple[bool, str, str]:
    if not raw_name or not isinstance(raw_name, str):
        return False, "", "文件名不能为空"

    basename = os.path.basename(raw_name.replace("\\", "/"))

    if not basename or basename in (".", ".."):
        return False, "", "文件名非法"

    if len(basename) > MAX_FILENAME_LEN:
        name, ext = os.path.splitext(basename)
        basename = name[:MAX_FILENAME_LEN - len(ext)] + ext

    safe_name = _SAFE_NAME_PATTERN.sub("_", basename)

    safe_name = safe_name.lstrip(".")
    if not safe_name:
        return False, "", "文件名清理后为空"

    _, ext = os.path.splitext(safe_name)
    if ext.lower() not in ALLOWED_FILE_EXTENSIONS:
        return False, "", f"不支持的文件类型: {ext}"

    return True, safe_name, ""

def generate_storage_key(owner_id: str, filename: str) -> str:
    _, ext = os.path.splitext(filename)
    file_uuid = str(uuid.uuid4())
    return f"user-files/{owner_id}/{file_uuid}{ext.lower()}"

def validate_file_content(data: bytes, expected_ext: str) -> Tuple[bool, str]:
    magic_map = {
        b"\xff\xd8\xff": [".jpg", ".jpeg"],
        b"\x89PNG\r\n\x1a\n": [".png"],
        b"GIF87a": [".gif"],
        b"GIF89a": [".gif"],
        b"%PDF": [".pdf"],
        b"PK\x03\x04": [".docx", ".xlsx", ".pptx", ".zip"],
    }

    ext_lower = expected_ext.lower()
    for magic, exts in magic_map.items():
        if data[:len(magic)] == magic:
            if ext_lower in exts:
                return True, ""

            return False, f"文件内容与扩展名 {ext_lower} 不匹配"

    return True, ""
