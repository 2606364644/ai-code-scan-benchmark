

import os
import re
import gzip
import time
import logging
from typing import List, Optional, Dict, Any

from app.models.log_entry import (
    LogQueryRequest,
    LogQueryResult,
    REGISTERED_SERVICES,
    MAX_LINES_PER_REQUEST,
    MAX_LOG_FILE_SIZE,
    ALLOWED_LOG_LEVELS,
)
from app.utils.log_path_resolver import resolve_log_file_path

logger = logging.getLogger(__name__)

LOG_ROOT_DIR = os.environ.get("LOG_ROOT_DIR", "/var/log/app")

MAX_LINE_LENGTH = 10 * 1024

def _read_log_file(file_path: str, start_line: int, max_lines: int) -> List[str]:
    lines = []
    try:

        if file_path.endswith(".gz"):
            opener = gzip.open
            mode = "rt"
        else:
            opener = open
            mode = "r"

        with opener(file_path, mode, encoding="utf-8", errors="replace") as f:
            current_line = 0
            for raw_line in f:
                if current_line < start_line:
                    current_line += 1
                    continue
                if len(lines) >= max_lines:
                    break

                line = raw_line.rstrip("\n")
                if len(line) > MAX_LINE_LENGTH:
                    line = line[:MAX_LINE_LENGTH] + "...[TRUNCATED]"
                lines.append(line)
                current_line += 1
    except (IOError, OSError) as e:
        logger.error("日志文件读取失败: path=%s, error=%s", file_path, str(e))
        raise

    return lines

def _count_file_lines(file_path: str) -> int:
    
    count = 0
    try:
        with open(file_path, "r", encoding="utf-8", errors="replace") as f:
            for _ in f:
                count += 1
    except Exception:
        return -1
    return count

def _filter_lines_by_level(lines: List[str], log_level: str) -> List[str]:
    
    level_upper = log_level.upper()
    return [line for line in lines if f"[{level_upper}]" in line or f" {level_upper} " in line]

def _filter_lines_by_keyword(lines: List[str], keyword: str) -> List[str]:
    
    return [line for line in lines if keyword in line]

class LogViewerService:
    

    def __init__(self, audit_logger=None):
        self._audit = audit_logger

    def query_logs(self, query: LogQueryRequest) -> Dict[str, Any]:

        max_lines = min(query.max_lines, MAX_LINES_PER_REQUEST)

        safe, log_path, err = resolve_log_file_path(
            service_name=query.service_name,
            log_date=query.log_date,
            log_root=LOG_ROOT_DIR,
            allowed_services=REGISTERED_SERVICES,
        )

        if not safe:
            logger.warning(
                "日志路径校验失败: operator=%s, service=%s, date=%s, err=%s",
                query.operator_id,
                query.service_name,
                query.log_date,
                err,
            )
            return {"success": False, "error": err}

        if not os.path.isfile(log_path):
            return {
                "success": False,
                "error": f"日志文件不存在: {query.service_name} {query.log_date}",
            }

        file_size = os.path.getsize(log_path)
        if file_size > MAX_LOG_FILE_SIZE:
            return {"success": False, "error": }

        if self._audit:
            self._audit.log(
                operator_id=query.operator_id,
                action="log_view",
                resource=f"{query.service_name}/{query.log_date}",
            )

        try:

            lines = _read_log_file(log_path, query.start_line, max_lines * 3)
        except Exception as e:
            return {"success": False, "error": f"日志读取失败: {str(e)}"}

        if query.log_level and query.log_level in ALLOWED_LOG_LEVELS:
            lines = _filter_lines_by_level(lines, query.log_level)

        if query.keyword:

            lines = _filter_lines_by_keyword(lines, query.keyword[:200])

        if query.reverse_order:
            lines = list(reversed(lines))

        has_more = len(lines) > max_lines
        returned_lines = lines[:max_lines]

        total_lines = _count_file_lines(log_path)

        result = LogQueryResult(
            service_name=query.service_name,
            log_date=query.log_date,
            total_lines=total_lines,
            returned_lines=len(returned_lines),
            lines=returned_lines,
            has_more=has_more,
            file_size_bytes=file_size,
        )

        logger.info(
            "日志查询完成: operator=%s, service=%s, date=%s, lines=%d",
            query.operator_id,
            query.service_name,
            query.log_date,
            len(returned_lines),
        )

        return {
            "success": True,
            "data": {
                "service_name": result.service_name,
                "log_date": result.log_date,
                "total_lines": result.total_lines,
                "returned_lines": result.returned_lines,
                "has_more": result.has_more,
                "file_size_bytes": result.file_size_bytes,
                "lines": result.lines,
            },
        }
