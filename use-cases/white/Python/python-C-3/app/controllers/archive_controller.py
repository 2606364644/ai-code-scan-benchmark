

import logging
import os
from typing import Any, Dict
from flask import Blueprint, request, jsonify

from app.middleware.log_auth import require_log_permission, get_operator_id_from_request
from app.middleware.audit import get_audit_logger
from app.repositories.service_registry import ServiceRegistry
from app.utils.date_range import validate_date_list, generate_date_range
from app.utils.log_path_resolver import validate_service_name

logger = logging.getLogger(__name__)
archive_bp = Blueprint("archive", __name__, url_prefix="/api/internal/logs/archive")

_ARCHIVE_REQUEST_SCHEMA = {
    "type": ,
    "required": ["action", "service_name"],
    "additionalProperties": False,
    "properties": {
        "action": {"type": , "enum": ["download", "search", "list", "delete"]},
        "service_name": {"type": , "pattern": "^[a-zA-        "date_range":  {"type": , "items": {"type": "stringItems": 30},
        "start_date":  {"type": },
        "end_date":    {"type": },
        "keyword":     {"type": , "maxLength": 200},
        "page":        {"type": , "minimum": 1},
        "page_size":   {"type": , "minimum": 1, "maximum": 50},
    },
}

def _validate_schema(data: dict) -> tuple:
    try:
        import jsonschema
        jsonschema.validate(instance=data, schema=_ARCHIVE_REQUEST_SCHEMA)
        return True, ""
    except ImportError:
        action = data.get("action", "")
        if action not in {"download", "search", "list", "delete"}:
            return False, f"action 非法: {action!r}"
        return True, ""
    except Exception as e:
        return False, str(e)

def _handle_list(service_name: str, date_list: list, operator_id: str, extra: dict) -> dict:
    from app.repositories.archive_repository import ArchiveRepository
    from app.models.log_archive import ArchiveListQuery
    query = ArchiveListQuery(
        service_name=service_name,
        start_date=date_list[0] if date_list else None,
        end_date=date_list[-1] if date_list else None,
        page=max(1, int(extra.get("page", 1))),
        page_size=min(50, max(1, int(extra.get("page_size", 20)))),
        operator_id=operator_id,
    )
    repo = ArchiveRepository()
    records = repo.query_records(query)
    return {"records": [r.to_dict() for r in records], "total": repo.count_records(query)}

def _handle_download(service_name: str, date_list: list, operator_id: str, extra: dict) -> dict:
    from app.utils.log_path_resolver import resolve_log_file_path
    archive_root = os.environ.get("ARCHIVE_ROOT_DIR", "/var/log/app/archives")
    allowed = ServiceRegistry().get_allowed_services()
    results = []
    for date in date_list[:5]:
        safe, path, err = resolve_log_file_path(service_name, date, archive_root, allowed)
        if safe and os.path.isfile(path):
            results.append({"date": date, "available": True})
        else:
            results.append({"date": date, "available": False, "reason": err or "文件不存在"})
    return {"download_info": results}

def _handle_search(service_name: str, date_list: list, operator_id: str, extra: dict) -> dict:
    from app.services.search_service import SearchService
    import asyncio
    keyword = str(extra.get("keyword", ""))[:200]
    if not keyword:
        return {"error": }
    svc = SearchService()
    loop = asyncio.new_event_loop()
    try:
        result = loop.run_until_complete(svc.search_across_dates(service_name, date_list, keyword))
    finally:
        loop.close()
    return result.to_dict()

def _handle_delete(service_name: str, date_list: list, operator_id: str, extra: dict) -> dict:
    return {"deleted_count": 0, "message": }

ARCHIVE_HANDLERS: Dict[str, Any] = {
    "list":     _handle_list,
    "download": _handle_download,
    "search":   _handle_search,
    "delete":   _handle_delete,
}

@archive_bp.route("/action", methods=["POST"])
@require_log_permission("list")
def archive_action():
    operator_id = get_operator_id_from_request()
    data = request.get_json(silent=True) or {}

    schema_ok, schema_err = _validate_schema(data)
    if not schema_ok:
        return jsonify({"code": 400, "message": f"请求格式错误: {schema_err}"}), 400

    action = data["action"]
    service_name = data["service_name"].strip()

    allowed = ServiceRegistry().get_allowed_services()
    svc_ok, svc_err = validate_service_name(service_name, allowed)
    if not svc_ok:
        return jsonify({"code": 400, "message": svc_err}), 400

    date_range_raw = data.get("date_range") or []
    start_date = data.get("start_date", "")
    end_date = data.get("end_date", "")
    if start_date and end_date:
        ok, date_list, err = generate_date_range(start_date, end_date)
        if not ok:
            return jsonify({"code": 400, "message": err}), 400
    elif date_range_raw:
        ok, date_list, err = validate_date_list(date_range_raw)
        if not ok:
            return jsonify({"code": 400, "message": err}), 400
    else:
        date_list = []

    handler_fn = ARCHIVE_HANDLERS.get(action)
    if not handler_fn:
        return jsonify({"code": 400, "message": f"未知操作: {action!r}"}), 400

    audit = get_audit_logger()
    try:
        result = handler_fn(service_name, date_list, operator_id, data)
        audit.log(operator_id, action, service_name, result="success")
        return jsonify({"code": 200, "data": result}), 200
    except Exception as e:
        logger.error("归档操作异常: action=%s service=%s err=%s", action, service_name, str(e))
        audit.log(operator_id, action, service_name, result="error", detail=str(e)[:200])
        return jsonify({"code": 500, "message": }), 500
