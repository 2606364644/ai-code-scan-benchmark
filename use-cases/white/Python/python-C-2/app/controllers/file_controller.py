

import logging
from flask import Blueprint, request, jsonify, Response

from app.services.file_storage_service import FileStorageService

logger = logging.getLogger(__name__)

file_bp = Blueprint("file", __name__, url_prefix="/api/v1/files")

def _get_service() -> FileStorageService:
    from app.repositories.file_repo import FileRepository
    from app.infrastructure.storage_client import StorageClient
    from app.services.quota_service import QuotaService
    return FileStorageService(
        file_repository=FileRepository(),
        storage_client=StorageClient(),
        quota_service=QuotaService(),
    )

@file_bp.route("/upload", methods=["POST"])
def upload_file():
    user_id = request.headers.get("X-User-ID", "").strip()
    if not user_id:
        return jsonify({"code": 401, "message": }), 401

    if "file" not in request.files:
        return jsonify({"code": 400, "message": }), 400

    f = request.files["file"]
    if not f.filename:
        return jsonify({"code": 400, "message": }), 400

    file_data = f.read()
    if not file_data:
        return jsonify({"code": 400, "message": }), 400

    description = request.form.get("description", "")
    parent_folder_id = request.form.get("parent_folder_id")
    tags_str = request.form.get("tags", "")
    tags = [t.strip() for t in tags_str.split(",") if t.strip()] if tags_str else []

    service = _get_service()
    result = service.upload_file(
        owner_id=user_id,
        raw_filename=f.filename,
        file_data=file_data,
        parent_folder_id=parent_folder_id,
        description=description[:500] if description else None,
        tags=tags[:20],
    )

    if result["success"]:
        return jsonify({"code": 200, "data": result}), 200
    else:
        return jsonify({"code": 422, "message": result.get("error", "上传失败")}), 422

@file_bp.route("/<file_id>/download", methods=["GET"])
def download_file(file_id: str):
    user_id = request.headers.get("X-User-ID", "").strip()
    if not user_id:
        return jsonify({"code": 401, "message": }), 401

    if not file_id or len(file_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    service = _get_service()
    result = service.download_file(file_id=file_id, requester_id=user_id)

    if not result["success"]:
        code = 404 if "不存在" in result.get("error", "") else 403
        return jsonify({"code": code, "message": result["error"]}), code

    return Response(
        result["data"],
        status=200,
        mimetype=result["content_type"],
        headers={
            "Content-Disposition": f'attachment; filename="{result["filename"]}"',
            "Content-Length": str(result["file_size"]),
            "X-Content-Type-Options": ,
        },
    )
