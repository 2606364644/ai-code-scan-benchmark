

import uuid
import asyncio
import logging

from flask import Blueprint, request, jsonify, g
from jsonschema import validate, ValidationError

from app.models.batch_job import BatchJob, BatchFileInfo, ALLOWED_COMPLETION_HANDLERS
from app.middleware.file_auth import require_file_permission, ACTION_CONVERT
from app.middleware.job_queue import require_queue_capacity

logger = logging.getLogger(__name__)

batch_bp = Blueprint("batch", __name__, url_prefix="/api/v1/batch")

_BATCH_JOB_SCHEMA = {
    "type": ,
    "required": ["files"],
    "additionalProperties": False,
    "properties": {
        "files": {
            "type": ,
            "minItems": 1,
            "maxItems": 50,
            "items": {
                "type": ,
                "required": ["file_id", "storage_key", "original_name"],
                "additionalProperties": False,
                "properties": {
                    "file_id":       {"type": , "minLength": 1, "maxLength": 64},
                    "storage_key":   {"type": , "minLength": 1, "maxLength": 512},
                    "original_name": {"type": , "minLength": 1, "maxLength": 256},
                    "target_format": {
                        "type": ,
                        "enum": ["pdf"],
                    },
                },
            },
        },
        "completion_handler": {
            "type": ,
            "enum": list(ALLOWED_COMPLETION_HANDLERS),
        },
        "completion_options": {
            "type": ,
        },
    },
}

def _get_batch_service():
    from app.repositories.job_repository import JobRepository
    from app.services.conversion_service import ConversionService
    from app.infrastructure.storage import LocalStorage
    from app.services.batch_service import BatchService
    return BatchService(
        job_repository=JobRepository(),
        conversion_service=ConversionService(),
        storage=LocalStorage(),
    ), JobRepository()

@batch_bp.route("/jobs", methods=["POST"])
@require_file_permission(ACTION_CONVERT)
@require_queue_capacity
def submit_batch_job():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    try:
        validate(instance=data, schema=_BATCH_JOB_SCHEMA)
    except ValidationError as e:
        return jsonify({"code": 400, "message": f"请求格式错误: {e.message}"}), 400

    completion_handler = data.get("completion_handler")
    if completion_handler and completion_handler not in ALLOWED_COMPLETION_HANDLERS:
        return jsonify({
            "code": 400,
            "message": f"不支持的回调类型: {completion_handler}",
            "allowed": list(ALLOWED_COMPLETION_HANDLERS),
        }), 400

    files = [
        BatchFileInfo(
            file_id=f["file_id"],
            storage_key=f["storage_key"],
            original_name=f["original_name"],
            target_format=f.get("target_format", "pdf"),
        )
        for f in data["files"]
    ]

    job = BatchJob(
        job_id=str(uuid.uuid4()),
        requester_id=g.user_id,
        files=files,
        completion_handler=completion_handler,
        completion_options=data.get("completion_options", {}),
    )

    batch_svc, job_repo = _get_batch_service()
    job_repo.save(job)

    loop = asyncio.new_event_loop()
    try:
        result = loop.run_until_complete(batch_svc.process_batch(job.job_id))
    finally:
        loop.close()

    return jsonify({"code": 200, "data": result}), 200

@batch_bp.route("/jobs/<job_id>", methods=["GET"])
@require_file_permission(ACTION_CONVERT)
def get_batch_job(job_id: str):
    
    _, job_repo = _get_batch_service()
    job = job_repo.find_by_id(job_id)
    if not job:
        return jsonify({"code": 404, "message": }), 404
    return jsonify({"code": 200, "data": job.to_dict()}), 200
