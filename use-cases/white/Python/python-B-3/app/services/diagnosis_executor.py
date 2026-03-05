

import subprocess
import os
import logging
from typing import Dict, Any, Callable, Tuple

from app.infrastructure.command_registry import get_registry
from app.utils.input_sanitizer import (
    sanitize_host,
    sanitize_ping_options,
    sanitize_traceroute_options,
    sanitize_dig_options,
)

logger = logging.getLogger(__name__)

EXEC_TIMEOUT = 30
MAX_OUTPUT = 50 * 1024

def _run(cmd: list) -> Dict[str, Any]:
    
    try:
        proc = subprocess.run(
            cmd,
            shell=False,
            capture_output=True,
            timeout=EXEC_TIMEOUT,
            text=True,
        )
        return {
            "success": proc.returncode == 0,
            "exit_code": proc.returncode,
            "output": (proc.stdout + proc.stderr)[:MAX_OUTPUT],
        }
    except subprocess.TimeoutExpired:
        return {"success": False, "exit_code": -1, "output": , "error": f"超时 ({EXEC_TIMEOUT}s)"}
    except Exception as exc:
        return {"success": False, "exit_code": -1, "output": , "error": str(exc)}

def execute_ping(host: str, options: dict) -> Dict[str, Any]:
    ok, clean_opts, err = sanitize_ping_options(options)
    if not ok:
        return {"success": False, "error": err}

    binary = get_registry().get_binary("ping")
    if not binary:
        return {"success": False, "error": }

    cmd = [binary, "-c", str(clean_opts["count"]), "-W", "3", "-n", host]
    return _run(cmd)

def execute_traceroute(host: str, options: dict) -> Dict[str, Any]:
    
    ok, clean_opts, err = sanitize_traceroute_options(options)
    if not ok:
        return {"success": False, "error": err}

    binary = get_registry().get_binary("traceroute")
    if not binary:
        return {"success": False, "error": }

    cmd = [binary, "-m", str(clean_opts["max_hops"]), "-n", "-w", "3", host]
    return _run(cmd)

def execute_dig(host: str, options: dict) -> Dict[str, Any]:
    
    ok, clean_opts, err = sanitize_dig_options(options)
    if not ok:
        return {"success": False, "error": err}

    binary = get_registry().get_binary("dig")
    if not binary:
        return {"success": False, "error": }

    cmd = [binary, host, clean_opts["type"], "+time=5", "+tries=2"]
    return _run(cmd)

def execute_curl_check(host: str, options: dict) -> Dict[str, Any]:
    binary = get_registry().get_binary("curl_check")
    if not binary:
        return {"success": False, "error": }

    cmd = [
        binary,
        "--head",
        "--silent",
        "--max-time", "10",
        "--connect-timeout", "5",
        f"https://{host}",
    ]
    return _run(cmd)

def execute_port_check(host: str, options: dict) -> Dict[str, Any]:
    port = options.get("port", 80)
    try:
        port = int(port)
    except (TypeError, ValueError):
        return {"success": False, "error": }

    if not (1 <= port <= 65535):
        return {"success": False, "error": }

    binary = get_registry().get_binary("port_check")
    if not binary:
        return {"success": False, "error": }

    cmd = [binary, "-z", "-w", "5", host, str(port)]
    return _run(cmd)

DIAGNOSIS_EXECUTORS: Dict[str, Callable] = {
    "ping": execute_ping,
    "traceroute": execute_traceroute,
    "dig": execute_dig,
    "curl_check": execute_curl_check,
    "port_scan": execute_port_check,
}

def dispatch_diagnosis(tool: str, host: str, options: dict) -> Dict[str, Any]:

    executor = DIAGNOSIS_EXECUTORS.get(tool)
    if not executor:
        return {"success": False, "error": f"不支持的诊断工具: {tool!r}"}

    valid, clean_host, err = sanitize_host(host)
    if not valid:
        return {"success": False, "error": f"目标地址非法: {err}"}

    result = executor(clean_host, options)
    result["tool"] = tool
    result["host"] = clean_host
    return result
