

import io
import uuid
import logging
from flask import Blueprint, request, jsonify, g

from app.utils.image_validator import validate_image, detect_format_from_magic
from app.services.resize_service import ResizeService, ALLOWED_AVATAR_SIZES

logger = logging.getLogger(__name__)

media_bp = Blueprint("media", __name__, url_prefix="/api/v1/media")

MAX_UPLOAD_SIZE = 5 * 1024 * 1024

_ACCEPTABLE_MIME_HINTS = {
    "image/jpeg", "image/png", "image/gif", "image/webp", "image/bmp",
    "application/octet-stream",
}

_resize_service = ResizeService()

def _get_caller_id() -> str:
    return request.headers.get("X-User-ID", "").strip()

@media_bp.route("/avatar/upload", methods=["POST"])
def upload_local_avatar():
    caller_id = _get_caller_id()
    if not caller_id:
        return jsonify({"code": 401, "message": }), 401

    if "file" not in request.files:
        return jsonify({"code": 400, "message": }), 400

    uploaded_file = request.files["file"]
    if not uploaded_file.filename:
        return jsonify({"code": 400, "message": }), 400

    data = uploaded_file.read(MAX_UPLOAD_SIZE + 1)
    if len(data) > MAX_UPLOAD_SIZE:
        return jsonify({"code": 413, "message": f"文件大小超过限制 {MAX_UPLOAD_SIZE // 1024 // 1024}MB"}), 413

    if len(data) == 0:
        return jsonify({"code": 400, "message": }), 400

    detected_format = detect_format_from_magic(data)
    if not detected_format:
        return jsonify({"code": 415, "message": }), 415

    valid, err = validate_image(data, detected_format)
    if not valid:
        logger.warning("本地上传图片校验失败: user_id=%s, format=%s, reason=%s",
                       caller_id, detected_format, err)
        return jsonify({"code": 422, "message": f"图片校验失败: {err}"}), 422

    avatar_size = request.form.get("avatar_size", "medium")
    if avatar_size not in ALLOWED_AVATAR_SIZES:
        return jsonify({
            "code": 400,
            "message": f"avatar_size 无效，允许值: {sorted(ALLOWED_AVATAR_SIZES)}",
        }), 400

    try:
        resized_data, width, height = _resize_service.resize(data, avatar_size)
    except ValueError as e:
        return jsonify({"code": 422, "message": str(e)}), 422

    media_id = str(uuid.uuid4())
    logger.info("本地头像上传完成: user_id=%s, media_id=%s, format=%s, %dx%d",
                caller_id, media_id, detected_format, width, height)

    return jsonify({
        "code": 200,
        "data": {
            "media_id": media_id,
            "format": detected_format,
            "size": avatar_size,
            "width": width,
            "height": height,
            "bytes": len(resized_data),
        },
    }), 200

@media_bp.route("/avatar/<media_id>", methods=["DELETE"])
def delete_media(media_id: str):
    
    caller_id = _get_caller_id()
    if not caller_id:
        return jsonify({"code": 401, "message": }), 401

    if not media_id or len(media_id) != 36:
        return jsonify({"code": 400, "message": }), 400

    logger.info("删除媒体资源: caller_id=%s, media_id=%s", caller_id, media_id)
    return jsonify({"code": 200, "message": }), 200

@media_bp.route("/avatar/sizes", methods=["GET"])
def list_avatar_sizes():
    
    preset_info = {}
    for size_name in ALLOWED_AVATAR_SIZES:
        dims = _resize_service.get_preset_dimensions(size_name)
        if dims:
            preset_info[size_name] = {"width": dims[0], "height": dims[1]}
    return jsonify({"code": 200, "data": preset_info}), 200
