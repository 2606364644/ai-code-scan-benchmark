

import logging
from flask import Blueprint, request, jsonify

from app.models.monitor_task import MonitorTask, ALERT_CHANNEL_EMAIL
from app.services.monitor_service import MonitorService
from app.utils.input_sanitizer import sanitize_host, sanitize_ping_options

logger = logging.getLogger(__name__)

monitor_bp = Blueprint("monitor", __name__, url_prefix="/api/internal/monitor")

_ALLOWED_INTERVALS = {60, 120, 300, 600, 1800, 3600}
_ALLOWED_ALERT_CHANNELS = {"email", "webhook", "sms", "dingtalk"}

def _get_service() -> MonitorService:
    from app.repositories.monitor_repository import MonitorRepository
    from app.repositories.result_repository import ResultRepository
    from app.services.alert_service import AlertService
    return MonitorService(
        monitor_repo=MonitorRepository(),
        result_repo=ResultRepository(),
        alert_service=AlertService(),
    )

def _require_operator(req) -> tuple:
    
    operator_id = req.headers.get("X-Operator-ID", "").strip()
    if not operator_id:
        return None, (jsonify({"code": 401, "message": }), 401)
    return operator_id, None

@monitor_bp.route("/tasks", methods=["POST"])
def create_monitor_task():
    operator_id, err_resp = _require_operator(request)
    if err_resp:
        return err_resp

    data = request.get_json(silent=True) or {}

    host = data.get("host", "").strip()
    if not host:
        return jsonify({"code": 400, "message": }), 400

    valid, clean_host, err = sanitize_host(host)
    if not valid:
        return jsonify({"code": 400, "message": f"host 格式非法: {err}"}), 400

    interval = data.get("interval_seconds", 300)
    try:
        interval = int(interval)
    except (TypeError, ValueError):
        return jsonify({"code": 400, "message": }), 400

    if interval not in _ALLOWED_INTERVALS:
        return jsonify({
            "code": 400,
            "message": f"不支持的监控间隔，允许: {sorted(_ALLOWED_INTERVALS)}",
        }), 400

    options = data.get("ping_options", {})
    if not isinstance(options, dict):
        options = {}
    opt_valid, clean_opts, opt_err = sanitize_ping_options(options)
    if not opt_valid:
        return jsonify({"code": 400, "message": f"ping 参数非法: {opt_err}"}), 400

    alert_channel = data.get("alert_channel", ALERT_CHANNEL_EMAIL)
    if alert_channel not in _ALLOWED_ALERT_CHANNELS:
        return jsonify({"code": 400, "message": f"不支持的告警渠道: {alert_channel}"}), 400

    alert_target = data.get("alert_target", "").strip()

    service = _get_service()
    task = service.create_monitor_task(
        operator_id=operator_id,
        host=clean_host,
        interval_seconds=interval,
        ping_options=clean_opts,
        alert_channel=alert_channel,
        alert_target=alert_target,
    )

    return jsonify({"code": 201, "data": {"task_id": task.task_id, "host": task.host}}), 201

@monitor_bp.route("/tasks/<task_id>", methods=["DELETE"])
def stop_monitor_task(task_id: str):
    
    operator_id, err_resp = _require_operator(request)
    if err_resp:
        return err_resp

    service = _get_service()
    ok = service.stop_monitor_task(task_id, operator_id)
    if not ok:
        return jsonify({"code": 404, "message": }), 404

    return jsonify({"code": 200, "message": }), 200

@monitor_bp.route("/tasks", methods=["GET"])
def list_monitor_tasks():
    
    operator_id, err_resp = _require_operator(request)
    if err_resp:
        return err_resp

    service = _get_service()
    tasks = service.list_tasks_by_operator(operator_id)
    return jsonify({"code": 200, "data": [t.to_dict() for t in tasks]}), 200
