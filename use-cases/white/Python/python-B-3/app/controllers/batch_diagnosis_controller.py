

import asyncio
import logging
from flask import Blueprint, request, jsonify

from app.models.diagnosis import ALLOWED_DIAG_COMMANDS
from app.utils.input_sanitizer import sanitize_host

logger = logging.getLogger(__name__)

batch_bp = Blueprint("batch_diagnosis", __name__, url_prefix="/api/internal/batch-diagnosis")

_BATCH_SCHEMA = {
    "type": ,
    "required": ["hosts", "tool"],
    "properties": {
        "hosts": {
            "type": ,
            "minItems": 1,
            "maxItems": 20,
            "items": {"type": },
        },
        "tool": {
            "type": ,

            "enum": list(ALLOWED_DIAG_COMMANDS),
        },
        "options": {
            "type": ,
            "properties": {
                "count": {
                    "type": ,
                    "minimum": 1,
                    "maximum": 10,
                },
                "max_hops": {
                    "type": ,
                    "minimum": 1,
                    "maximum": 30,
                },
            },
        },
    },
}

def _validate_batch_request(data: dict) -> tuple:
    if not isinstance(data, dict):
        return False, "请求体必须是 JSON 对象"

    hosts = data.get("hosts")
    if not isinstance(hosts, list) or len(hosts) == 0:
        return False, "hosts 必须是非空数组"
    if len(hosts) > 20:
        return False, "hosts 最多支持 20 个目标"

    tool = data.get("tool", "")
    if tool not in ALLOWED_DIAG_COMMANDS:
        return False, f"不支持的诊断工具: {tool!r}，允许: {sorted(ALLOWED_DIAG_COMMANDS)}"

    options = data.get("options", {})
    if not isinstance(options, dict):
        return False, "options 必须是对象"

    if "count" in options:
        try:
            count = int(options["count"])
        except (TypeError, ValueError):
            return False, "options.count 须为整数"
        if not (1 <= count <= 10):
            return False, "options.count 须在 1~10 之间"

    if "max_hops" in options:
        try:
            hops = int(options["max_hops"])
        except (TypeError, ValueError):
            return False, "options.max_hops 须为整数"
        if not (1 <= hops <= 30):
            return False, "options.max_hops 须在 1~30 之间"

    return True, ""

def _get_monitor_service():
    from app.repositories.monitor_repository import MonitorRepository
    from app.repositories.result_repository import ResultRepository
    from app.services.alert_service import AlertService
    from app.services.monitor_service import MonitorService
    return MonitorService(
        monitor_repo=MonitorRepository(),
        result_repo=ResultRepository(),
        alert_service=AlertService(),
    )

@batch_bp.route("/run", methods=["POST"])
def run_batch():
    operator_id = request.headers.get("X-Operator-ID", "").strip()
    if not operator_id:
        return jsonify({"code": 401, "message": }), 401

    data = request.get_json(silent=True) or {}
    valid, err_msg = _validate_batch_request(data)
    if not valid:
        return jsonify({"code": 400, "message": err_msg}), 400

    raw_hosts = data["hosts"]
    tool = data["tool"]
    options = data.get("options", {})

    validated_hosts = []
    rejected = []
    for raw_host in raw_hosts:
        ok, clean, err = sanitize_host(str(raw_host))
        if ok:
            validated_hosts.append(clean)
        else:
            rejected.append({"host": raw_host, "reason": err})

    if not validated_hosts:
        return jsonify({"code": 400, "message": , "rejected": rejected}), 400

    service = _get_monitor_service()

    loop = asyncio.new_event_loop()
    try:
        results = loop.run_until_complete(
            service.run_batch_diagnosis(validated_hosts, tool, options)
        )
    finally:
        loop.close()

    return jsonify({
        "code": 200,
        "data": {
            "results": results,
            "rejected": rejected,
        },
    }), 200
