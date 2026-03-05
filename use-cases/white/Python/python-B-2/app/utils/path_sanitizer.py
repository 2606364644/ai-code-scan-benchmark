

import os
import logging
from typing import Optional

logger = logging.getLogger(__name__)

class PathTraversalError(ValueError):
    pass

def resolve_safe_path(base_dir: str, untrusted_relative: str) -> str:

    safe_base = os.path.realpath(os.path.abspath(base_dir))

    candidate = os.path.realpath(os.path.join(safe_base, untrusted_relative))

    if not candidate.startswith(safe_base + os.sep) and candidate != safe_base:
        logger.warning(
            "路径穿越尝试: base=%s, input=%r, resolved=%s",
            safe_base,
            untrusted_relative,
            candidate,
        )
        raise PathTraversalError(
            f"非法路径: {untrusted_relative!r} 超出允许范围"
        )

    return candidate

def sanitize_filename(filename: str) -> str:

    name = os.path.basename(filename)

    safe_chars = set(
        "abcdefghijklmnopqrstuvwxyz"
        "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
        "0123456789._-"
    )
    sanitized = "".join(c for c in name if c in safe_chars)
    if not sanitized:
        raise ValueError(f"文件名 {filename!r} 不包含任何合法字符")
    return sanitized

def assert_within_workdir(file_path: str, work_dir: str) -> str:
    safe_base = os.path.realpath(os.path.abspath(work_dir))
    resolved = os.path.realpath(os.path.abspath(file_path))

    if not resolved.startswith(safe_base + os.sep) and resolved != safe_base:
        raise PathTraversalError(
            f"路径 {file_path!r} 不在工作目录 {work_dir!r} 内"
        )
    return resolved
