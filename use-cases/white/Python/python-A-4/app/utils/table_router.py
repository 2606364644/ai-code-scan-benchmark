

import re
import logging
from typing import List

from app.utils.year_validator import validate_year, YearValidationError

logger = logging.getLogger(__name__)

_ORDER_TABLE_PREFIX = "t_order_"

_TABLE_NAME_RE = re.compile(r'^t_order_\d{4}$')

class TableRouteError(ValueError):
    

def get_table_name(year) -> str:
    try:
        year_int = validate_year(year)
    except YearValidationError as exc:
        raise TableRouteError(str(exc)) from exc

    table_name = f"{_ORDER_TABLE_PREFIX}{year_int}"

    if not _TABLE_NAME_RE.match(table_name):
        logger.error("表名格式异常（不应发生）: %r", table_name)
        raise TableRouteError(f"表名格式异常: {table_name!r}")

    return table_name

def get_table_names_for_range(year_from: int, year_to: int) -> List[str]:
    tables = []
    for year in range(year_from, year_to + 1):
        tables.append(get_table_name(year))
    return tables
