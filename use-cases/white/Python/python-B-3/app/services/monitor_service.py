

import asyncio
import logging
import time
import uuid
import subprocess
import os
from typing import List, Dict, Any, Optional

from app.models.monitor_task import MonitorTask
from app.models.diagnosis_result import DiagnosisResult
from app.models.diagnosis import COMMAND_BINARIES, DIAG_CMD_PING
from app.utils.input_sanitizer import (
    sanitize_host,
    sanitize_ping_options,
    sanitize_traceroute_options,
    sanitize_dig_options,
)
from app.utils.result_parser import parse_output

logger = logging.getLogger(__name__)

EXEC_TIMEOUT = 30
MAX_CONCURRENT = 10
MAX_ACTIVE_PER_OPERATOR = 20

class MonitorService:
    

    def __init__(self, monitor_repo, result_repo, alert_service):
        self._monitor_repo = monitor_repo
        self._result_repo = result_repo
        self._alert_service = alert_service

    def create_monitor_task(
        self,
        operator_id: str,
        host: str,
        interval_seconds: int,
        ping_options: Dict[str, Any],
        alert_channel: str,
        alert_target: str,
    ) -> MonitorTask:
        active_count = self._monitor_repo.count_active_by_operator(operator_id)
        if active_count >= MAX_ACTIVE_PER_OPERATOR:
            raise ValueError(f"每个操作员最多同时创建 {MAX_ACTIVE_PER_OPERATOR} 个监控任务")

        task = MonitorTask.create(
            operator_id=operator_id,
            host=host,
            interval_seconds=interval_seconds,
            ping_options=ping_options,
            alert_channel=alert_channel,
            alert_target=alert_target,
        )
        self._monitor_repo.save(task)
        return task

    def stop_monitor_task(self, task_id: str, operator_id: str) -> bool:
        task = self._monitor_repo.find_by_id(task_id)
        if not task or task.operator_id != operator_id:
            return False
        task.stop()
        self._monitor_repo.update(task)
        return True

    def list_tasks_by_operator(self, operator_id: str) -> List[MonitorTask]:
        return self._monitor_repo.find_by_operator(operator_id)

    async def run_batch_diagnosis(
        self,
        hosts: list,
        tool: str,
        options: dict,
    ) -> List[Dict[str, Any]]:
        semaphore = asyncio.Semaphore(MAX_CONCURRENT)

        async def limited_diagnose(host: str) -> Dict[str, Any]:
            async with semaphore:
                return await self.diagnose_single(host, tool, options)

        tasks = [limited_diagnose(host) for host in hosts]
        results = await asyncio.gather(*tasks, return_exceptions=True)

        output = []
        for host, res in zip(hosts, results):
            if isinstance(res, Exception):
                output.append({"host": host, "success": False, "error": str(res)})
            else:
                output.append(res)
        return output

    async def diagnose_single(
        self,
        host: str,
        tool: str,
        options: dict,
    ) -> Dict[str, Any]:
        loop = asyncio.get_event_loop()
        result = await loop.run_in_executor(
            None,
            self._sync_diagnose,
            host,
            tool,
            options,
        )
        return result

    def _sync_diagnose(
        self,
        host: str,
        tool: str,
        options: dict,
    ) -> Dict[str, Any]:
        from app.infrastructure.command_registry import CommandRegistry
        registry = CommandRegistry()
        binary = registry.get_binary(tool)
        if not binary:
            return {"host": host, "success": False, "error": f"工具未注册: {tool}"}

        if not os.path.isfile(binary):
            return {"host": host, "success": False, "error": f"工具未安装: {binary}"}

        args = self._build_args(tool, host, options)
        if args is None:
            return {"host": host, "success": False, "error": }

        cmd = [binary] + args
        start_ts = time.time()
        try:
            proc = subprocess.run(
                cmd,
                shell=False,
                capture_output=True,
                timeout=EXEC_TIMEOUT,
                text=True,
            )
            duration_ms = (time.time() - start_ts) * 1000
            raw_output = (proc.stdout + proc.stderr)[:50 * 1024]
            result = DiagnosisResult.create(
                task_id=str(uuid.uuid4()),
                host=host,
                tool=tool,
                raw_output=raw_output,
                exit_code=proc.returncode,
                duration_ms=duration_ms,
            )
            parse_output(result)
            self._result_repo.save(result)
            return result.to_dict()
        except subprocess.TimeoutExpired:
            return {"host": host, "success": False, "error": f"超时 ({EXEC_TIMEOUT}s)"}
        except Exception as exc:
            logger.error("单次诊断异常: host=%s, tool=%s, error=%s", host, tool, str(exc))
            return {"host": host, "success": False, "error": str(exc)}

    def _build_args(self, tool: str, host: str, options: dict) -> Optional[List[str]]:
        
        if tool == DIAG_CMD_PING:
            ok, clean_opts, _ = sanitize_ping_options(options)
            if not ok:
                return None
            return ["-c", str(clean_opts["count"]), "-W", "3", "-n", host]

        from app.models.diagnosis import DIAG_CMD_TRACEROUTE, DIAG_CMD_DIG
        if tool == DIAG_CMD_TRACEROUTE:
            ok, clean_opts, _ = sanitize_traceroute_options(options)
            if not ok:
                return None
            return ["-m", str(clean_opts["max_hops"]), "-n", "-w", "3", host]

        if tool == DIAG_CMD_DIG:
            ok, clean_opts, _ = sanitize_dig_options(options)
            if not ok:
                return None
            return [host, clean_opts["type"], "+time=5", "+tries=2"]

        return [host]

    async def run_scheduled_check(self, monitor_task_id: str) -> None:
        
        task = self._monitor_repo.find_by_id(monitor_task_id)
        if not task or not task.is_active:
            return

        task.mark_run()
        self._monitor_repo.update(task)

        results = await self.run_batch_diagnosis([task.host], DIAG_CMD_PING, task.ping_options)
        result = results[0] if results else {"success": False, "error": }

        if not result.get("success"):
            task.record_failure()
            self._monitor_repo.update(task)
            await self._alert_service.maybe_alert(task, result)
        else:
            task.record_success()
            self._monitor_repo.update(task)
