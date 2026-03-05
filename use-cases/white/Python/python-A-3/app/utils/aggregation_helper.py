

import logging
from typing import Any, List, Dict, Optional

import app.utils.aggregation_helper as helper_module

logger = logging.getLogger(__name__)

ALLOWED_FORMATTERS = {"percent", "currency", "integer", "decimal", "date"}

def format_percent(value: Any) -> str:
    
    try:
        return f"{float(value) * 100:.2f}%"
    except (TypeError, ValueError):
        return "N/A"

def format_currency(value: Any, symbol: str = "¥") -> str:
    
    try:
        return f"{symbol}{float(value):,.2f}"
    except (TypeError, ValueError):
        return "N/A"

def format_integer(value: Any) -> str:
    
    try:
        return f"{int(float(value)):,}"
    except (TypeError, ValueError):
        return "N/A"

def format_decimal(value: Any, precision: int = 2) -> str:
    
    try:
        return f"{float(value):.{precision}f}"
    except (TypeError, ValueError):
        return "N/A"

def format_date(value: Any) -> str:
    
    if value is None:
        return ""
    return str(value)[:10]

def apply_formatter(formatter_type: str, value: Any) -> str:

    if formatter_type not in ALLOWED_FORMATTERS:
        raise ValueError(f"不支持的格式化器: {formatter_type!r}，允许值: {sorted(ALLOWED_FORMATTERS)}")

    formatter_fn = getattr(helper_module, f"format_{formatter_type}", None)
    if formatter_fn is None:
        raise ValueError(f"格式化函数 format_{formatter_type} 不存在")

    return formatter_fn(value)

def calculate_growth_rate(current: float, previous: float) -> Optional[float]:
    
    if previous == 0:
        return None
    try:
        return round((current - previous) / abs(previous) * 100, 2)
    except (TypeError, ZeroDivisionError):
        return None

def add_rank_to_rows(
    rows: List[Dict[str, Any]],
    sort_column: str,
    rank_column: str = "rank",
    descending: bool = True,
) -> List[Dict[str, Any]]:
    if not rows or sort_column not in rows[0]:
        return rows
    sorted_rows = sorted(rows, key=lambda r: r.get(sort_column, 0), reverse=descending)
    for i, row in enumerate(sorted_rows, start=1):
        row[rank_column] = i
    return sorted_rows

def calculate_subtotals(
    rows: List[Dict[str, Any]],
    numeric_columns: List[str],
) -> Dict[str, float]:
    
    totals: Dict[str, float] = {}
    for col in numeric_columns:
        try:
            totals[col] = sum(float(r.get(col, 0) or 0) for r in rows)
        except (TypeError, ValueError):
            totals[col] = 0.0
    return totals
