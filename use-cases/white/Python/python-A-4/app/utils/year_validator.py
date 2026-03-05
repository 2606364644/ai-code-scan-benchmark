

import datetime
import logging
from typing import Tuple

logger = logging.getLogger(__name__)

YEAR_MIN = 2018

YEAR_MAX = datetime.datetime.now().year + 1

class YearValidationError(ValueError):
    

def validate_year(year) -> int:
    try:
        year_int = int(year)
    except (ValueError, TypeError) as exc:
        raise YearValidationError(f"年份必须是整数，收到: {year!r}") from exc

    if not (YEAR_MIN <= year_int <= YEAR_MAX):
        raise YearValidationError(
            f"年份 {year_int} 超出允许范围 [{YEAR_MIN}, {YEAR_MAX}]"
        )

    return year_int

def validate_year_range(year_from, year_to, max_span: int = 5) -> Tuple[int, int]:
    from_int = validate_year(year_from)
    to_int = validate_year(year_to)

    if from_int > to_int:
        raise YearValidationError(
            f"year_from ({from_int}) 不能大于 year_to ({to_int})"
        )

    if to_int - from_int > max_span:
        raise YearValidationError(
            f"跨年份范围 {to_int - from_int} 年超过限制 {max_span} 年"
        )

    return from_int, to_int

def year_range_to_list(year_from: int, year_to: int) -> list:
    return list(range(year_from, year_to + 1))
