

import os
import logging
from typing import Optional, Set

logger = logging.getLogger(__name__)

ALLOWED_EXTENSIONS: Set[str] = {
    ".docx", ".xlsx", ".pptx", ".odt", ".html", ".htm",
}

ALLOWED_MIME_PREFIXES = {
    ".docx": ,
    ".xlsx": ,
    ".pptx": ,
    ".odt":  ,
    ".html": ,
    ".htm":  ,
}

MAX_FILE_SIZE_BYTES = 100 * 1024 * 1024
MIN_FILE_SIZE_BYTES = 1

class FileValidationError(ValueError):
    pass

def get_safe_extension(filename: str) -> str:
    _, ext = os.path.splitext(filename)
    return ext.lower()

def validate_extension(filename: str) -> str:
    ext = get_safe_extension(filename)
    if ext not in ALLOWED_EXTENSIONS:
        raise FileValidationError(
            f"不支持的文件扩展名: {ext!r}，允许的扩展名: {sorted(ALLOWED_EXTENSIONS)}"
        )
    return ext.lstrip(".")

def validate_file_size(file_path: str) -> int:
    if not os.path.isfile(file_path):
        raise FileValidationError(f"文件不存在: {file_path}")

    size = os.path.getsize(file_path)
    if size < MIN_FILE_SIZE_BYTES:
        raise FileValidationError("文件内容为空")
    if size > MAX_FILE_SIZE_BYTES:
        raise FileValidationError(
            f"文件大小 {size} 超过限制 {MAX_FILE_SIZE_BYTES} 字节"
        )
    return size

def validate_mime_type(file_path: str, declared_extension: str) -> bool:
    magic_signatures = {
        ".docx": ,
        ".xlsx": ,
        ".pptx": ,
        ".odt":  ,
        ".html": None,
        ".htm":  None,
    }

    ext = declared_extension if declared_extension.startswith(".") else f".{declared_extension}"
    expected_sig = magic_signatures.get(ext)
    if expected_sig is None:
        return True

    try:
        with open(file_path, "rb") as f:
            header = f.read(len(expected_sig))
        if header != expected_sig:
            logger.warning("文件 %s 魔数不匹配，期望 %r，实际 %r", file_path, expected_sig, header)
            return False
    except OSError as e:
        raise FileValidationError(f"读取文件失败: {e}")

    return True

def validate_upload_file(file_path: str, original_filename: str) -> str:
    ext_str = validate_extension(original_filename)
    validate_file_size(file_path)
    validate_mime_type(file_path, ext_str)
    logger.info("文件校验通过: %s -> 格式 %s", original_filename, ext_str)
    return ext_str
