

import re
import logging
from datetime import date, timedelta
from typing import List, Tuple

logger = logging.getLogger(__name__)

_DATE_PATTERN = re.compile(r'^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$')

MAX_DATE_SPAN_DAYS = 30

def is_valid_date(date_str: str) -> bool:
    
    if not date_str or not isinstance(date_str, str):
        return False
    return bool(_DATE_PATTERN.match(date_str))

def parse_date_safe(date_str: str) -> Tuple[bool, object]:
    if not is_valid_date(date_str):
        return False, None
    try:
        year, month, day = map(int, date_str.split("-"))
        d = date(year, month, day)
        return True, d
    except ValueError as e:
        logger.warning("日期解析失败: %r -> %s", date_str, str(e))
        return False, None

def generate_date_range(start_date: str, end_date: str) -> Tuple[bool, List[str], str]:
    ok_s, d_start = parse_date_safe(start_date)
    if not ok_s:
        return False, [], f"起始日期格式非法: {start_date!r}"

    ok_e, d_end = parse_date_safe(end_date)
    if not ok_e:
        return False, [], f"结束日期格式非法: {end_date!r}"

    if d_start > d_end:
        return False, [], "起始日期不能晚于结束日期"

    span = (d_end - d_start).days
    if span > MAX_DATE_SPAN_DAYS:
        return False, [], f"日期跨度超出上限 {MAX_DATE_SPAN_DAYS} 天"

    date_list = []
    current = d_start
    while current <= d_end:
        date_list.append(current.strftime("%Y-%m-%d"))
        current += timedelta(days=1)

    return True, date_list, ""

def validate_date_list(date_list: list) -> Tuple[bool, List[str], str]:
    if not date_list or not isinstance(date_list, list):
        return False, [], "日期列表不能为空"

    if len(date_list) > MAX_DATE_SPAN_DAYS:
        return False, [], f"日期列表长度超出上限 {MAX_DATE_SPAN_DAYS}"

    valid_dates = []
    for item in date_list:
        if is_valid_date(item):
            valid_dates.append(item)
        else:
            logger.warning("日期列表中包含非法日期，已跳过: %r", item)

    if not valid_dates:
        return False, [], "日期列表中无合法日期"

    return True, valid_dates, ""
