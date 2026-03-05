

import logging
from flask import Blueprint, request, jsonify

from app.middleware.upload_auth import require_admin

logger = logging.getLogger(__name__)

admin_file_bp = Blueprint("admin_file", __name__, url_prefix="/api/v1/admin/files")

MAX_PAGE_SIZE = 200

def _get_file_repo():
    from app.repositories.file_repository import FileRepository
    return FileRepository()

def _get_quota_service():
    from app.services.quota_service import QuotaService
    return QuotaService()

@admin_file_bp.route("", methods=["GET"])
@require_admin
def list_all_files():
    
    try:
        limit = min(int(request.args.get("limit", 50)), MAX_PAGE_SIZE)
        offset = max(int(request.args.get("offset", 0)), 0)
    except (ValueError, TypeError):
        return jsonify({"code": 400, "message": }), 400

    include_deleted = request.args.get("include_deleted", "false").lower() == "true"
    repo = _get_file_repo()
    records = repo.list_all_paginated(limit=limit, offset=offset, include_deleted=include_deleted)
    total = repo.total_count(include_deleted=include_deleted)

    return jsonify({
        "code": 200,
        "data": {
            "total": total,
            "limit": limit,
            "offset": offset,
            "items": [
                {
                    "file_id": r.file_id,
                    "owner_id": r.owner_id,
                    "original_name": r.original_name,
                    "file_size": r.file_size,
                    "content_type": r.content_type,
                    "status": r.status,
                    "created_at": r.created_at,
                    "deleted_at": r.deleted_at,
                }
                for r in records
            ],
        },
    }), 200

@admin_file_bp.route("/<file_id>", methods=["DELETE"])
@require_admin
def force_delete_file(file_id: str):
    
    if not file_id or len(file_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    repo = _get_file_repo()
    record = repo.find_by_id(file_id)
    if not record:
        return jsonify({"code": 404, "message": }), 404

    if record.deleted_at is not None:
        return jsonify({"code": 409, "message": }), 409

    repo.soft_delete(file_id)
    quota_svc = _get_quota_service()
    quota_svc.decrement(record.owner_id, record.file_size)

    from app.repositories.share_repository import ShareRepository
    share_repo = ShareRepository()
    revoked_count = share_repo.revoke_by_file_id(file_id)

    logger.warning(
        "管理员强制删除文件: file_id=%s, owner=%s, revoked_shares=%d",
        file_id, record.owner_id, revoked_count,
    )
    return jsonify({"code": 200, "message": , "revoked_shares": revoked_count}), 200

@admin_file_bp.route("/quota/<user_id>", methods=["GET"])
@require_admin
def get_user_quota(user_id: str):
    
    if not user_id or len(user_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    quota_svc = _get_quota_service()
    quota = quota_svc.get_quota_info(user_id)
    return jsonify({"code": 200, "data": quota}), 200

@admin_file_bp.route("/quota/<user_id>", methods=["PUT"])
@require_admin
def update_user_quota(user_id: str):
    
    if not user_id or len(user_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    body = request.get_json(silent=True)
    if not body or not isinstance(body, dict):
        return jsonify({"code": 400, "message": }), 400

    bytes_limit = body.get("bytes_limit")
    file_count_limit = body.get("file_count_limit")

    if bytes_limit is None and file_count_limit is None:
        return jsonify({"code": 400, "message": }), 400

    quota_svc = _get_quota_service()
    result = quota_svc.set_quota(
        user_id=user_id,
        bytes_limit=int(bytes_limit) if bytes_limit is not None else None,
        file_count_limit=int(file_count_limit) if file_count_limit is not None else None,
    )

    if not result["success"]:
        return jsonify({"code": 400, "message": result["error"]}), 400

    logger.info("管理员调整配额: user=%s, new_quota=%s", user_id, result["quota"])
    return jsonify({"code": 200, "data": result["quota"]}), 200

@admin_file_bp.route("/stats", methods=["GET"])
@require_admin
def get_storage_stats():
    
    repo = _get_file_repo()
    total_files = repo.total_count(include_deleted=False)
    total_including_deleted = repo.total_count(include_deleted=True)
    return jsonify({
        "code": 200,
        "data": {
            "active_files": total_files,
            "total_files_including_deleted": total_including_deleted,
        },
    }), 200
