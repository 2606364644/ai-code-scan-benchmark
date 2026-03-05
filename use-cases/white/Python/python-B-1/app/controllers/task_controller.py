

import asyncio
import logging
from flask import Blueprint, request, jsonify, g

from app.middleware.job_auth import require_auth, require_task_owner
from app.services.queue_service import QueueService, PRESET_HANDLERS
from app.models.media_task import TASK_STATUS_QUEUED

logger = logging.getLogger(__name__)

task_bp = Blueprint("task", __name__, url_prefix="/api/v1/tasks")

PRESET_REQUEST_SCHEMA = {
    "type": ,
    "required": ["source_key", "preset"],
    "properties": {
        "source_key": {"type": , "minLength": 1, "maxLength": 512},
        "preset": {"type": , "enum": list(PRESET_HANDLERS.keys())},
        "media_type": {"type": , "enum": ["video", "audio"]},
    },
    "additionalProperties": False,
}

def _validate_preset_request(data: dict) -> str:
    if not isinstance(data, dict):
        return "请求体必须是 JSON 对象"
    source_key = data.get("source_key", "")
    if not source_key or not isinstance(source_key, str):
        return "source_key 不能为空"
    preset = data.get("preset", "")
    if preset not in PRESET_HANDLERS:
        return f"不支持的预设: {preset}，允许值: {list(PRESET_HANDLERS.keys())}"
    return ""

def _get_queue_service() -> QueueService:
    from app.repositories.task_repository import TranscodeTaskRepository
    from app.services.transcode_service import TranscodeService
    from app.infrastructure.worker import get_storage_client
    repo = TranscodeTaskRepository()
    svc = TranscodeService(task_repository=repo, storage_client=get_storage_client())
    return QueueService(task_repository=repo, transcode_service=svc)

def _get_task_repo():
    from app.repositories.task_repository import TranscodeTaskRepository
    return TranscodeTaskRepository()

@task_bp.route("/preset", methods=["POST"])
@require_auth
def submit_preset_task():
    data = request.get_json(silent=True) or {}
    error_msg = _validate_preset_request(data)
    if error_msg:
        return jsonify({"code": 400, "message": error_msg}), 400

    user_id = g.current_user_id
    source_key = data["source_key"]
    preset_name = data["preset"]
    media_type = data.get("media_type", "video")

    queue_svc = _get_queue_service()
    task = queue_svc.enqueue_from_preset(user_id, source_key, preset_name, media_type)
    if task is None:
        return jsonify({"code": 400, "message": }), 400

    return jsonify({
        "code": 201,
        "data": {
            "task_id": task.task_id,
            "status": task.status,
            "preset": preset_name,
        },
    }), 201

@task_bp.route("/<task_id>", methods=["GET"])
@require_auth
def get_task_status(task_id: str):
    
    repo = _get_task_repo()
    task = repo.find_by_id(task_id)
    if task is None:
        return jsonify({"code": 404, "message": }), 404

    if g.current_user_id != task.user_id and g.current_user_role != "admin":
        return jsonify({"code": 403, "message": }), 403

    return jsonify({
        "code": 200,
        "data": {
            "task_id": task.task_id,
            "status": task.status,
            "progress": task.progress,
            "media_type": task.media_type,
            "output_path": task.output_path if task.status == "done" else None,
            "error_message": task.error_message,
            "created_at": task.created_at,
            "completed_at": task.completed_at,
        },
    })

@task_bp.route("/<task_id>/cancel", methods=["POST"])
@require_auth
def cancel_task(task_id: str):
    
    repo = _get_task_repo()
    task = repo.find_by_id(task_id)
    if task is None:
        return jsonify({"code": 404, "message": }), 404

    if g.current_user_id != task.user_id and g.current_user_role != "admin":
        return jsonify({"code": 403, "message": }), 403

    if task.status != TASK_STATUS_QUEUED:
        return jsonify({"code": 409, "message": f"任务状态为 {task.status}，无法取消"}), 409

    success = repo.cancel(task_id, g.current_user_id)
    if not success:
        return jsonify({"code": 409, "message": }), 409

    return jsonify({"code": 200, "message": })

@task_bp.route("/presets", methods=["GET"])
def list_presets():
    
    from app.models.transcode_config import list_presets as _list
    return jsonify({"code": 200, "data": _list()})
