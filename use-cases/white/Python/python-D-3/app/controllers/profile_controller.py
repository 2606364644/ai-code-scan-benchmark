

import logging
import uuid
from flask import Blueprint, request, jsonify, g

from app.utils.url_canonicalizer import canonicalize

logger = logging.getLogger(__name__)

profile_bp = Blueprint("profile", __name__, url_prefix="/api/v1/users/<user_id>/profile")

_IMPORT_AVATAR_SCHEMA = {
    "type": ,
    "required": ["url"],
    "additionalProperties": False,
    "properties": {
        "url": {
            "type": ,
            "format": ,
            "minLength": 10,
            "maxLength": 2048,
        },
        "avatar_size": {
            "type": ,
            "enum": ["thumbnail", "small", "medium", "large"],
        },
        "cdn_provider": {
            "type": ,
            "enum": ["aliyun", "tencent", "aws_s3", "local"],
        },
    },
}

_UPDATE_PROFILE_SCHEMA = {
    "type": ,
    "additionalProperties": False,
    "properties": {
        "display_name": {"type": , "minLength": 1, "maxLength": 64},
        "bio": {"type": , "maxLength": 500},
        "visibility": {"type": , "enum": ["public", "private", "friends"]},
    },
}

def _validate_schema(data: dict, schema: dict):
    
    try:
        import jsonschema
        jsonschema.validate(instance=data, schema=schema)
        return True, ""
    except ImportError:

        for required_field in schema.get("required", []):
            if required_field not in data:
                return False, f"缺少必填字段: {required_field}"
        return True, ""
    except Exception as e:
        return False, str(e)

def _get_profile_service():
    from app.repositories.profile_repository import ProfileRepository
    from app.repositories.task_repository import TaskRepository
    return ProfileRepository(), TaskRepository()

@profile_bp.route("", methods=["GET"])
def get_profile(user_id: str):
    
    caller_id = request.headers.get("X-User-ID", "")
    profile_repo, _ = _get_profile_service()
    profile = profile_repo.find_by_user_id(user_id)
    if not profile:
        return jsonify({"code": 404, "message": }), 404

    include_private = (caller_id == user_id)
    return jsonify({"code": 200, "data": profile.to_dict(include_private=include_private)}), 200

@profile_bp.route("", methods=["PUT"])
def update_profile(user_id: str):
    
    caller_id = request.headers.get("X-User-ID", "")
    if caller_id != user_id:
        return jsonify({"code": 403, "message": }), 403

    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    valid, err = _validate_schema(data, _UPDATE_PROFILE_SCHEMA)
    if not valid:
        return jsonify({"code": 400, "message": f"请求参数错误: {err}"}), 400

    profile_repo, _ = _get_profile_service()
    profile = profile_repo.find_by_user_id(user_id)
    if not profile:
        return jsonify({"code": 404, "message": }), 404

    try:
        if "display_name" in data:
            profile.update_display_name(data["display_name"])
        if "bio" in data:
            profile.update_bio(data.get("bio"))
        if "visibility" in data:
            profile.set_visibility(data["visibility"])
    except ValueError as e:
        return jsonify({"code": 400, "message": str(e)}), 400

    profile_repo.update(profile)
    return jsonify({"code": 200, "data": profile.to_dict(include_private=True)}), 200

@profile_bp.route("/avatar/import", methods=["POST"])
def import_remote_avatar(user_id: str):
    caller_id = request.headers.get("X-User-ID", "")
    if caller_id != user_id:
        return jsonify({"code": 403, "message": }), 403

    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    valid, err = _validate_schema(data, _IMPORT_AVATAR_SCHEMA)
    if not valid:
        return jsonify({"code": 400, "message": f"参数校验失败: {err}"}), 400

    raw_url = data["url"]
    avatar_size = data.get("avatar_size", "medium")

    normalized_url, canon_err = canonicalize(raw_url)
    if not normalized_url:
        logger.warning("URL 规范化拒绝: user_id=%s, url=%s, reason=%s", user_id, raw_url, canon_err)
        return jsonify({"code": 400, "message": f"URL 不合法: {canon_err}"}), 400

    from app.services.avatar_import_service import AvatarImportService
    from app.repositories.task_repository import TaskRepository
    from app.models.avatar import AvatarImportTask

    task_repo = TaskRepository()
    task = AvatarImportTask(
        task_id=str(uuid.uuid4()),
        user_id=user_id,
        source_url=normalized_url,
    )
    task_repo.save(task)

    return jsonify({
        "code": 202,
        "message": ,
        "data": {"task_id": task.task_id, "avatar_size": avatar_size},
    }), 202
