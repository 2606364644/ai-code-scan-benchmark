

import logging
import time
from typing import Optional

from flask import Blueprint, request, jsonify, g

from app.middleware.auth_middleware import require_auth, require_admin
from app.middleware.rate_limit import rate_limit, RATE_LIMIT_SCHEDULE
from app.utils.schema_validator import validate_or_raise, SCHEDULE_CONFIG_SCHEMA, SchemaValidationError
from app.models.export_config import (
    ALLOWED_SCHEDULE_INTERVALS,
    ScheduledExportConfig,
)

logger = logging.getLogger(__name__)

schedule_bp = Blueprint("schedule", __name__, url_prefix="/api/v1/schedules")

_schedules: dict = {}

def _get_schedule_service():
    from app.infrastructure.db import get_db_session
    from app.repositories.task_repo import ExportTaskRepository
    from app.infrastructure.storage_client import StorageClient
    from app.services.export_service import ExportService
    from app.services.schedule_service import ScheduleService

    export_svc = ExportService(
        db_session=get_db_session(),
        task_repository=ExportTaskRepository(),
        storage_client=StorageClient(),
    )
    return ScheduleService(export_service=export_svc, task_repository=ExportTaskRepository())

@schedule_bp.route("/", methods=["POST"])
@require_auth
@rate_limit(RATE_LIMIT_SCHEDULE, key_prefix="create_schedule")
def create_schedule():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    try:
        validate_or_raise(data, SCHEDULE_CONFIG_SCHEMA)
    except SchemaValidationError as e:
        return jsonify({"code": 400, "message": str(e), "errors": e.errors}), 400

    owner_id = getattr(g, "current_user_id", "")
    svc = _get_schedule_service()

    try:
        schedule = svc.create_schedule(
            name=data["name"],
            module=data["module"],
            interval_minutes=int(data["interval_minutes"]),
            owner_id=owner_id,
            sort_column=data.get("sort_column"),
            sort_order=data.get("sort_order", "DESC"),
            notify_email=data.get("notify_email"),
        )
    except ValueError as e:
        return jsonify({"code": 400, "message": str(e)}), 400

    _schedules[schedule.schedule_id] = schedule

    return jsonify({
        "code": 201,
        "data": {
            "schedule_id": schedule.schedule_id,
            "name": schedule.name,
            "module": schedule.module,
            "sort_column": schedule.sort_column,
            "sort_order": schedule.sort_order,
            "interval_minutes": schedule.interval_minutes,
            "next_run_at": schedule.next_run_at,
            "enabled": schedule.enabled,
        },
    }), 201

@schedule_bp.route("/", methods=["GET"])
@require_auth
def list_schedules():
    
    owner_id = getattr(g, "current_user_id", "")
    user_schedules = [
        s for s in _schedules.values()
        if s.owner_id == owner_id
    ]
    return jsonify({
        "code": 200,
        "total": len(user_schedules),
        "items": [
            {
                "schedule_id": s.schedule_id,
                "name": s.name,
                "module": s.module,
                "interval_minutes": s.interval_minutes,
                "enabled": s.enabled,
                "last_run_at": s.last_run_at,
                "next_run_at": s.next_run_at,
            }
            for s in user_schedules
        ],
    }), 200

@schedule_bp.route("/<schedule_id>", methods=["GET"])
@require_auth
def get_schedule(schedule_id: str):
    
    owner_id = getattr(g, "current_user_id", "")
    schedule = _schedules.get(schedule_id)
    if schedule is None:
        return jsonify({"code": 404, "message": }), 404
    if schedule.owner_id != owner_id and not getattr(g, "is_admin", False):
        return jsonify({"code": 403, "message": }), 403

    return jsonify({
        "code": 200,
        "data": {
            "schedule_id": schedule.schedule_id,
            "name": schedule.name,
            "module": schedule.module,
            "sort_column": schedule.sort_column,
            "sort_order": schedule.sort_order,
            "interval_minutes": schedule.interval_minutes,
            "export_format": schedule.export_format,
            "notify_email": schedule.notify_email,
            "enabled": schedule.enabled,
            "last_run_at": schedule.last_run_at,
            "next_run_at": schedule.next_run_at,
            "created_at": schedule.created_at,
        },
    }), 200

@schedule_bp.route("/<schedule_id>/enable", methods=["PATCH"])
@require_auth
def toggle_schedule(schedule_id: str):
    
    owner_id = getattr(g, "current_user_id", "")
    schedule = _schedules.get(schedule_id)
    if schedule is None:
        return jsonify({"code": 404, "message": }), 404
    if schedule.owner_id != owner_id:
        return jsonify({"code": 403, "message": }), 403

    data = request.get_json(silent=True) or {}
    enabled = bool(data.get("enabled", not schedule.enabled))
    schedule.enabled = enabled

    return jsonify({
        "code": 200,
        "schedule_id": schedule_id,
        "enabled": schedule.enabled,
    }), 200

@schedule_bp.route("/<schedule_id>/trigger", methods=["POST"])
@require_auth
@rate_limit(RATE_LIMIT_SCHEDULE, key_prefix="manual_trigger")
def manual_trigger(schedule_id: str):
    
    owner_id = getattr(g, "current_user_id", "")
    schedule = _schedules.get(schedule_id)
    if schedule is None:
        return jsonify({"code": 404, "message": }), 404
    if schedule.owner_id != owner_id and not getattr(g, "is_admin", False):
        return jsonify({"code": 403, "message": }), 403

    svc = _get_schedule_service()
    try:
        result = svc.trigger_scheduled_export(schedule)
    except ValueError as e:
        return jsonify({"code": 422, "message": str(e)}), 422

    return jsonify({
        "code": 200,
        "message": ,
        "result": {k: v for k, v in result.items() if k != "data"},
    }), 200

@schedule_bp.route("/<schedule_id>", methods=["DELETE"])
@require_auth
def delete_schedule(schedule_id: str):
    
    owner_id = getattr(g, "current_user_id", "")
    schedule = _schedules.get(schedule_id)
    if schedule is None:
        return jsonify({"code": 404, "message": }), 404
    if schedule.owner_id != owner_id and not getattr(g, "is_admin", False):
        return jsonify({"code": 403, "message": }), 403

    del _schedules[schedule_id]
    logger.info("定时任务已删除: schedule_id=%s, by=%s", schedule_id, owner_id)
    return jsonify({"code": 200, "message": }), 200

@schedule_bp.route("/admin/run-due", methods=["POST"])
@require_admin
def run_due_schedules():
    
    svc = _get_schedule_service()
    all_schedules = list(_schedules.values())
    result = svc.run_all_due(all_schedules)
    return jsonify({"code": 200, "data": result}), 200
