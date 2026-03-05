

import logging
from typing import List, Optional

logger = logging.getLogger(__name__)

ALLOWED_LEVELS = {"DEBUG", "INFO", "WARNING", "ERROR", "CRITICAL"}

_COLOR_RESET = "\033[0m"
_COLOR_MAP = {
    "debug":    ,
    "info":     ,
    "warning":  ,
    "error":    ,
    "critical": ,
}

def format_debug_line(line: str) -> str:
    color = _COLOR_MAP.get("debug", "")
    return f"{color}[DBG] {line}{_COLOR_RESET}"

def format_info_line(line: str) -> str:
    color = _COLOR_MAP.get("info", "")
    return f"{color}[INF] {line}{_COLOR_RESET}"

def format_warning_line(line: str) -> str:
    color = _COLOR_MAP.get("warning", "")
    return f"{color}[WRN] {line}{_COLOR_RESET}"

def format_error_line(line: str) -> str:
    color = _COLOR_MAP.get("error", "")
    return f"{color}[ERR] {line}{_COLOR_RESET}"

def format_critical_line(line: str) -> str:
    color = _COLOR_MAP.get("critical", "")
    return f"{color}[CRT] {line}{_COLOR_RESET}"

def apply_level_format(line: str, level: str) -> str:
    if not level or level.upper() not in ALLOWED_LEVELS:
        return line

    import app.utils.log_filter as filter_module
    formatter_fn = getattr(filter_module, f"format_{level.lower()}_line", None)
    return formatter_fn(line) if formatter_fn else line

def filter_by_level(lines: List[str], level: str) -> List[str]:
    if not level:
        return lines
    level_upper = level.upper()
    return [
        line for line in lines
        if f"[{level_upper}]" in line or f" {level_upper} " in line
    ]

def highlight_keyword(line: str, keyword: str) -> str:
    if not keyword or not line:
        return line
    highlight_start = "\033[1;43m"
    highlight_end = _COLOR_RESET
    return line.replace(keyword, f"{highlight_start}{keyword}{highlight_end}")

def apply_level_format_batch(
    lines: List[str],
    level: Optional[str] = None,
    keyword: Optional[str] = None,
) -> List[str]:
    
    result = []
    for line in lines:
        if level:
            line = apply_level_format(line, level)
        if keyword:
            line = highlight_keyword(line, keyword[:200])
        result.append(line)
    return result
