

import logging
from flask import Blueprint, request, jsonify

from app.services.transcode_service import TranscodeService
from app.models.media_task import ALLOWED_OUTPUT_FORMATS, MEDIA_TYPE_VIDEO, MEDIA_TYPE_AUDIO

logger = logging.getLogger(__name__)

transcode_bp = Blueprint("transcode", __name__, url_prefix="/api/v1/media/transcode")

def _get_service() -> TranscodeService:
    from app.repositories.task_repo import TranscodeTaskRepository
    from app.infrastructure.storage_client import StorageClient
    return TranscodeService(
        task_repository=TranscodeTaskRepository(),
        storage_client=StorageClient(),
    )

@transcode_bp.route("/tasks", methods=["POST"])
def create_task():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    user_id = request.headers.get("X-User-ID", "").strip()
    if not user_id:
        return jsonify({"code": 401, "message": }), 401

    source_key = data.get("source_storage_key", "").strip()
    if not source_key:
        return jsonify({"code": 400, "message": }), 400

    media_type = data.get("media_type", MEDIA_TYPE_VIDEO)
    if media_type not in (MEDIA_TYPE_VIDEO, MEDIA_TYPE_AUDIO):
        return jsonify({"code": 400, "message": f"不支持的 media_type: {media_type}"}), 400

    options = data.get("options", {})
    if not isinstance(options, dict):
        return jsonify({"code": 400, "message": }), 400

    output_format = options.get("output_format", "mp4")
    if output_format not in ALLOWED_OUTPUT_FORMATS:
        return jsonify({
            "code": 400,
            "message": f"不支持的输出格式: {output_format}",
            "allowed": list(ALLOWED_OUTPUT_FORMATS),
        }), 400

    service = _get_service()
    task = service.create_task(user_id, source_key, media_type, options)
    result = service.execute_task(task.task_id)

    if result["success"]:
        return jsonify({"code": 200, "data": result}), 200
    else:
        return jsonify({"code": 422, "message": result.get("error", "转码失败")}), 422
