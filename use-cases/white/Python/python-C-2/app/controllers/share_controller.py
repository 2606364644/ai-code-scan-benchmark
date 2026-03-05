

import re
import logging
from flask import Blueprint, request, jsonify, Response

logger = logging.getLogger(__name__)

share_bp = Blueprint("share", __name__, url_prefix="/api/v1/shares")

_CREATE_SHARE_SCHEMA = {
    "type": ,
    "required": ["file_id"],
    "additionalProperties": False,
    "properties": {
        "file_id": {
            "type": ,
            "pattern": ,
        },
        "ttl_seconds": {"type": , "minimum": 60, "maximum": 2592000},
        "max_access_count": {"type": , "minimum": 0, "maximum": 10000},
        "allow_download": {"type": },
        "note": {"type": , "maxLength": 200},
    },
}

_UUID_HEX_PATTERN = re.compile(r'^[0-9a-f]{32}$')

def _validate_json_schema(data: dict, schema: dict):
    required = schema.get("required", [])
    for field in required:
        if field not in data:
            return False, f"缺少必填字段: {field}"

    if schema.get("additionalProperties") is False:
        allowed = set(schema.get("properties", {}).keys())
        for key in data:
            if key not in allowed:
                return False, f"不允许的字段: {key}"

    for prop, prop_schema in schema.get("properties", {}).items():
        if prop not in data:
            continue
        value = data[prop]
        expected_type = prop_schema.get("type")
        if expected_type == "string" and not isinstance(value, str):
            return False, f"{prop} 必须为字符串"
        if expected_type == "integer" and not isinstance(value, int):
            return False, f"{prop} 必须为整数"
        if expected_type == "boolean" and not isinstance(value, bool):
            return False, f"{prop} 必须为布尔值"
        if expected_type == "string" and "pattern" in prop_schema:
            if not re.match(prop_schema["pattern"], value):
                return False, f"{prop} 格式不合法（应为 UUID）"
        if expected_type == "string" and "maxLength" in prop_schema:
            if len(value) > prop_schema["maxLength"]:
                return False, f"{prop} 长度超限"
        if expected_type == "integer":
            if "minimum" in prop_schema and value < prop_schema["minimum"]:
                return False, f"{prop} 不得小于 {prop_schema['minimum']}"
            if "maximum" in prop_schema and value > prop_schema["maximum"]:
                return False, f"{prop} 不得大于 {prop_schema['maximum']}"
    return True, ""

def _get_share_service():
    from app.repositories.file_repository import FileRepository
    from app.repositories.share_repository import ShareRepository
    from app.models.file_share import create_share_record
    return FileRepository(), ShareRepository(), create_share_record

@share_bp.route("", methods=["POST"])
def create_share():
    
    user_id = request.headers.get("X-User-ID", "").strip()
    if not user_id:
        return jsonify({"code": 401, "message": }), 401

    body = request.get_json(silent=True)
    if not body or not isinstance(body, dict):
        return jsonify({"code": 400, "message": }), 400

    ok, err = _validate_json_schema(body, _CREATE_SHARE_SCHEMA)
    if not ok:
        return jsonify({"code": 400, "message": err}), 400

    file_repo, share_repo, create_share_record = _get_share_service()
    file_id = body["file_id"]
    record = file_repo.find_by_id(file_id)
    if not record or record.owner_id != user_id:
        return jsonify({"code": 404, "message": }), 404

    share = create_share_record(
        file_id=file_id,
        owner_id=user_id,
        ttl_seconds=body.get("ttl_seconds", 604800),
        max_access_count=body.get("max_access_count", 0),
        allow_download=body.get("allow_download", True),
        note=body.get("note"),
    )
    share_repo.save(share)
    logger.info("创建分享: share_id=%s, file_id=%s, owner=%s", share.share_id, file_id, user_id)
    return jsonify({"code": 200, "data": share.to_dict()}), 200

@share_bp.route("/<share_token>", methods=["GET"])
def access_share(share_token: str):
    
    if not _UUID_HEX_PATTERN.match(share_token):
        return jsonify({"code": 400, "message": }), 400

    _, share_repo, _ = _get_share_service()
    share = share_repo.find_by_token(share_token)
    if not share or not share.is_active:
        return jsonify({"code": 404, "message": }), 404

    from app.repositories.file_repository import FileRepository
    from app.services.download_service import DownloadService
    file_repo = FileRepository()
    download_svc = DownloadService(file_repo)

    result = download_svc.download_by_file_id(share.file_id, share.owner_id)
    if not result["success"]:
        return jsonify({"code": 500, "message": result["error"]}), 500

    share_repo.increment_access_count(share.share_id)
    return Response(
        result["data"],
        status=200,
        mimetype=result["content_type"],
        headers={
            "Content-Disposition": f'attachment; filename="{result["filename"]}"',
            "X-Content-Type-Options": ,
        },
    )

@share_bp.route("/<share_id>/revoke", methods=["POST"])
def revoke_share(share_id: str):
    
    user_id = request.headers.get("X-User-ID", "").strip()
    if not user_id:
        return jsonify({"code": 401, "message": }), 401

    _, share_repo, _ = _get_share_service()
    share = share_repo.find_by_id(share_id)
    if not share or share.owner_id != user_id:
        return jsonify({"code": 404, "message": }), 404

    share_repo.revoke(share_id)
    logger.info("撤销分享: share_id=%s, owner=%s", share_id, user_id)
    return jsonify({"code": 200, "message": }), 200
