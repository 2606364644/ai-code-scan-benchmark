

import uuid
import subprocess
import logging
import time
import os
from typing import Dict, Any, List

from app.models.diagnosis import (
    DiagnosticTask,
    DiagTarget,
    COMMAND_BINARIES,
    DIAG_CMD_PING,
    DIAG_CMD_TRACEROUTE,
    DIAG_CMD_DIG,
    DIAG_CMD_NSLOOKUP,
    DIAG_CMD_CURL_HEADERS,
)
from app.utils.input_sanitizer import (
    sanitize_host,
    sanitize_ping_options,
    sanitize_traceroute_options,
    sanitize_dig_options,
)

logger = logging.getLogger(__name__)

EXEC_TIMEOUT = 30

MAX_OUTPUT_LEN = 50 * 1024

class DiagCommandBuildError(ValueError):
    pass

def _build_ping_args(host: str, options: dict) -> List[str]:
    
    return [
        "-c", str(options["count"]),
        "-W", "3",
        "-n",
        host,
    ]

def _build_traceroute_args(host: str, options: dict) -> List[str]:
    
    return [
        "-m", str(options["max_hops"]),
        "-n",
        "-w", "3",
        host,
    ]

def _build_dig_args(host: str, options: dict) -> List[str]:
    
    return [
        host,
        options["type"],
        "+time=5",
        "+tries=2",
    ]

def _build_nslookup_args(host: str, options: dict) -> List[str]:
    return [host]

def _build_curl_headers_args(host: str, options: dict) -> List[str]:
    
    return [
        "--head",
        "--silent",
        "--max-time", "10",
        "--connect-timeout", "5",
        f"https://{host}",
    ]

_ARG_BUILDERS = {
    DIAG_CMD_PING: (_build_ping_args, sanitize_ping_options),
    DIAG_CMD_TRACEROUTE: (_build_traceroute_args, sanitize_traceroute_options),
    DIAG_CMD_DIG: (_build_dig_args, sanitize_dig_options),
    DIAG_CMD_NSLOOKUP: (_build_nslookup_args, None),
    DIAG_CMD_CURL_HEADERS: (_build_curl_headers_args, None),
}

class DiagnosisService:
    

    def __init__(self, task_repository, audit_logger):
        self._task_repo = task_repository
        self._audit = audit_logger

    def create_task(
        self,
        operator_id: str,
        command: str,
        host: str,
        options: dict,
    ) -> DiagnosticTask:
        
        task = DiagnosticTask(
            task_id=str(uuid.uuid4()),
            operator_id=operator_id,
            command=command,
            target=DiagTarget(host=host),
            options=options,
        )
        self._task_repo.save(task)
        return task

    def execute_task(self, task_id: str) -> Dict[str, Any]:
        task = self._task_repo.find_by_id(task_id)
        if not task:
            return {"success": False, "error": }

        command = task.command
        raw_host = task.target.host

        valid, clean_host, err = sanitize_host(raw_host)
        if not valid:
            task.mark_failed(f"目标地址校验失败: {err}")
            self._task_repo.update(task)
            return {"success": False, "error": err}

        arg_builder, option_sanitizer = _ARG_BUILDERS[command]

        if option_sanitizer:
            opt_valid, clean_options, opt_err = option_sanitizer(task.options)
            if not opt_valid:
                task.mark_failed(f"命令选项校验失败: {opt_err}")
                self._task_repo.update(task)
                return {"success": False, "error": opt_err}
        else:
            clean_options = task.options

        args = arg_builder(clean_host, clean_options)

        binary = COMMAND_BINARIES[command]

        if not os.path.isfile(binary):
            return {"success": False, "error": f"诊断工具未安装: {binary}"}

        cmd = [binary] + args

        self._audit.log(
            operator_id=task.operator_id,
            action="diagnosis_execute",
            command=" ".join(cmd),
            task_id=task_id,
        )

        task.mark_running()
        self._task_repo.update(task)

        try:

            result = subprocess.run(
                cmd,
                shell=False,
                capture_output=True,
                timeout=EXEC_TIMEOUT,
                text=True,
            )
            output = (result.stdout + result.stderr)[:MAX_OUTPUT_LEN]
            task.mark_done(output, result.returncode)
            self._task_repo.update(task)

            return {
                "success": True,
                "task_id": task_id,
                "output": output,
                "exit_code": result.returncode,
            }

        except subprocess.TimeoutExpired:
            task.mark_timeout()
            self._task_repo.update(task)
            return {"success": False, "error": f"命令执行超时 ({EXEC_TIMEOUT}s)"}

        except Exception as e:
            logger.error("诊断执行异常: task_id=%s, error=%s", task_id, str(e))
            task.mark_failed(str(e))
            self._task_repo.update(task)
            return {"success": False, "error": str(e)}
