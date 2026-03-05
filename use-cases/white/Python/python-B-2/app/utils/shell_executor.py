

import os
import shlex
import subprocess
import logging
import time
from typing import List, Tuple, Optional

logger = logging.getLogger(__name__)

_ALLOWED_EXECUTABLES = {
    "/usr/bin/libreoffice",
    "/usr/bin/soffice",
    "/usr/bin/wkhtmltopdf",
    "/usr/local/bin/wkhtmltopdf",
    "/usr/bin/python3",
    "/usr/local/bin/python3",
}

DEFAULT_EXEC_TIMEOUT = 300
MAX_EXEC_TIMEOUT = 1800

MAX_OUTPUT_SIZE = 10 * 1024 * 1024

class ExecutionError(RuntimeError):
    def __init__(self, message: str, returncode: int = -1, stderr: str = ""):
        super().__init__(message)
        self.returncode = returncode
        self.stderr = stderr

def _resolve_executable(executable: str) -> str:

    abs_path = os.path.realpath(os.path.abspath(executable))

    if abs_path not in _ALLOWED_EXECUTABLES:
        raise ExecutionError(
            f"可执行文件 {executable!r} 不在允许列表中",
        )

    if not os.path.isfile(abs_path):
        raise ExecutionError(f"可执行文件不存在: {abs_path}")

    if not os.access(abs_path, os.X_OK):
        raise ExecutionError(f"可执行文件无执行权限: {abs_path}")

    return abs_path

def run_command(
    executable: str,
    args: List[str],
    cwd: Optional[str] = None,
    timeout: int = DEFAULT_EXEC_TIMEOUT,
    env: Optional[dict] = None,
) -> Tuple[int, str, str]:
    resolved = _resolve_executable(executable)

    timeout = min(int(timeout), MAX_EXEC_TIMEOUT)

    cmd = [resolved] + [str(a) for a in args]

    logger.info(
        "执行命令: %s (cwd=%s, timeout=%ds)",
        " ".join(shlex.quote(c) for c in cmd),
        cwd,
        timeout,
    )

    start_ts = time.time()
    try:

        proc = subprocess.run(
            cmd,
            shell=False,
            capture_output=True,
            timeout=timeout,
            cwd=cwd,
            env=env or os.environ.copy(),
        )
    except subprocess.TimeoutExpired:
        elapsed = time.time() - start_ts
        raise ExecutionError(f"命令执行超时 ({elapsed:.1f}s > {timeout}s)")
    except FileNotFoundError:
        raise ExecutionError(f"可执行文件未找到: {resolved}")

    stdout = proc.stdout.decode("utf-8", errors="replace")[:MAX_OUTPUT_SIZE]
    stderr = proc.stderr.decode("utf-8", errors="replace")[:MAX_OUTPUT_SIZE]
    elapsed = time.time() - start_ts

    logger.info(
        "命令执行完成: returncode=%d, elapsed=%.2fs",
        proc.returncode,
        elapsed,
    )

    if proc.returncode != 0:
        logger.warning("命令返回非零: %d, stderr=%s", proc.returncode, stderr[:500])

    return proc.returncode, stdout, stderr
