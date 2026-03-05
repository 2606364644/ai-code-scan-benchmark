

import os
import re
import logging
from typing import Tuple

logger = logging.getLogger(__name__)

_DATE_PATTERN = re.compile(r'^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$')

_SERVICE_NAME_PATTERN = re.compile(r'^[a-zA-Z][a-zA-Z0-9\-]{1,63}$')

_ALLOWED_LOG_EXTENSIONS = {".log", ".gz", ".zip"}

def validate_service_name(service_name: str, allowed_services: set) -> Tuple[bool, str]:
    if not service_name or not isinstance(service_name, str):
        return False, "service_name 不能为空"

    if not _SERVICE_NAME_PATTERN.match(service_name):
        logger.warning("服务名称格式非法: %r", service_name)
        return False, f"服务名称格式非法: {service_name!r}"

    if service_name not in allowed_services:
        logger.warning("未注册的服务名称: %r", service_name)
        return False, f"服务 {service_name!r} 未在系统中注册"

    return True, ""

def validate_log_date(log_date: str) -> Tuple[bool, str]:
    if not log_date or not isinstance(log_date, str):
        return False, "log_date 不能为空"

    if not _DATE_PATTERN.match(log_date):
        logger.warning("日志日期格式非法: %r", log_date)
        return False, f"日期格式非法: {log_date!r}，须为 YYYY-MM-DD"

    return True, ""

def resolve_log_file_path(
    service_name: str,
    log_date: str,
    log_root: str,
    allowed_services: set,
) -> Tuple[bool, str, str]:

    svc_valid, svc_err = validate_service_name(service_name, allowed_services)
    if not svc_valid:
        return False, "", svc_err

    date_valid, date_err = validate_log_date(log_date)
    if not date_valid:
        return False, "", date_err

    log_filename = f"{service_name}.{log_date}.log"
    candidate_path = os.path.join(log_root, service_name, log_filename)

    try:
        real_path = os.path.realpath(os.path.abspath(candidate_path))
        real_root = os.path.realpath(os.path.abspath(log_root))
    except Exception as e:
        return False, "", f"路径解析失败: {str(e)}"

    if not real_root.endswith(os.sep):
        real_root = real_root + os.sep

    if not real_path.startswith(real_root):
        logger.error(
            "目录穿越攻击拦截: real_path=%s, root=%s",
            real_path,
            real_root,
        )
        return False, "", "路径越界校验失败"

    return True, real_path, ""
