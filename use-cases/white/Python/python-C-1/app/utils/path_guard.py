

import os
import re
import logging
from typing import Tuple

logger = logging.getLogger(__name__)

_SAFE_FILENAME_PATTERN = re.compile(r'^[a-zA-Z0-9][a-zA-Z0-9_\-. ]{0,127}$')

_ALLOWED_EXTENSIONS = {".docx", ".pdf", ".xlsx", ".doc", ".xls", ".pptx", ".ppt"}

def is_safe_filename(filename: str) -> bool:
    if not filename or not isinstance(filename, str):
        return False

    if "/" in filename or "\\" in filename:
        return False

    if ".." in filename:
        return False

    if not _SAFE_FILENAME_PATTERN.match(filename):
        return False

    return True

def assert_within_root(file_path: str, root_dir: str) -> Tuple[bool, str]:
    try:

        real_path = os.path.realpath(os.path.abspath(file_path))
        real_root = os.path.realpath(os.path.abspath(root_dir))
    except Exception as e:
        return False, f"路径解析失败: {str(e)}"

    if not real_root.endswith(os.sep):
        real_root = real_root + os.sep

    if not real_path.startswith(real_root) and real_path != real_root.rstrip(os.sep):
        logger.warning(
            "目录穿越攻击拦截: real_path=%s, root=%s",
            real_path,
            real_root,
        )
        return False, f"访问路径越界: {file_path!r} 不在允许的目录内"

    return True, ""

def validate_template_file_path(
    filename: str,
    root_dir: str,
    category: str,
) -> Tuple[bool, str, str]:

    if not is_safe_filename(filename):
        return False, "", f"文件名格式非法: {filename!r}"

    _, ext = os.path.splitext(filename)
    if ext.lower() not in _ALLOWED_EXTENSIONS:
        return False, "", f"不允许的文件类型: {ext}"

    full_path = os.path.join(root_dir, category, filename)

    safe, err = assert_within_root(full_path, root_dir)
    if not safe:
        return False, "", err

    return True, full_path, ""
