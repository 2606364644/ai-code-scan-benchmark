

import logging
from flask import Blueprint, request, jsonify, g

from app.services.avatar_import_service import AvatarImportService

logger = logging.getLogger(__name__)

avatar_bp = Blueprint("avatar", __name__, url_prefix="/api/v1/users/<user_id>/avatar")

def _get_service() -> AvatarImportService:
    from app.repositories.avatar_repo import AvatarTaskRepository, AvatarRepository
    from app.infrastructure.storage_client import StorageClient
    return AvatarImportService(
        task_repository=AvatarTaskRepository(),
        avatar_repository=AvatarRepository(),
        storage_client=StorageClient(),
    )

@avatar_bp.route("/import", methods=["POST"])
def import_from_url(user_id: str):
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    source_url = data.get("source_url", "").strip()
    if not source_url:
        return jsonify({"code": 400, "message": }), 400

    if len(source_url) > 2048:
        return jsonify({"code": 400, "message": }), 400

    caller_id = request.headers.get("X-User-ID", "")
    if caller_id != user_id:
        return jsonify({"code": 403, "message": }), 403

    service = _get_service()
    task = service.create_import_task(user_id=user_id, source_url=source_url)

    result = service.process_import_task(task.task_id)

    if result["success"]:
        return jsonify({
            "code": 200,
            "data": {
                "avatar_id": result["avatar_id"],
                "task_id": task.task_id,
            },
        }), 200
    else:
        return jsonify({
            "code": 422,
            "message": result.get("error", "导入失败"),
        }), 422

@avatar_bp.route("/task/<task_id>", methods=["GET"])
def get_task_status(user_id: str, task_id: str):
    
    from app.repositories.avatar_repo import AvatarTaskRepository
    repo = AvatarTaskRepository()
    task = repo.find_by_id(task_id)
    if not task or task.user_id != user_id:
        return jsonify({"code": 404, "message": }), 404

    return jsonify({
        "code": 200,
        "data": {
            "task_id": task.task_id,
            "status": task.status,
            "error_message": task.error_message,
            "completed_at": task.completed_at,
        },
    }), 200
