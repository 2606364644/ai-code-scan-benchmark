

import os
import re
import logging
from functools import wraps
from flask import request, jsonify

logger = logging.getLogger(__name__)

ALLOWED_MIME_TYPES = {
    "video/mp4",
    "video/webm",
    "video/quicktime",
    "video/x-msvideo",
    "audio/mpeg",
    "audio/aac",
    "audio/ogg",
    "audio/flac",
    "audio/wav",
}

ALLOWED_EXTENSIONS = {
    "mp4", "webm", "mov", "avi",
    "mp3", "aac", "ogg", "flac", "wav",
}

MAX_FILE_SIZE_BYTES = 2 * 1024 * 1024 * 1024

_SAFE_FILENAME_PATTERN = re.compile(r'^[\w\-. ]{1,255}$')

def _get_extension(filename: str) -> str:
    
    _, ext = os.path.splitext(filename)
    return ext.lstrip(".").lower()

def validate_upload(f):
    @wraps(f)
    def decorated(*args, **kwargs):
        if "file" not in request.files:
            return jsonify({"code": 400, "message": }), 400

        file = request.files["file"]
        filename = file.filename or ""

        if not filename or not _SAFE_FILENAME_PATTERN.match(filename):
            return jsonify({"code": 400, "message": }), 400

        ext = _get_extension(filename)
        if ext not in ALLOWED_EXTENSIONS:
            return jsonify({
                "code": 415,
                "message": f"不支持的文件类型: .{ext}",
                "allowed": sorted(ALLOWED_EXTENSIONS),
            }), 415

        content_type = file.content_type or ""
        mime_base = content_type.split(";")[0].strip().lower()
        if mime_base not in ALLOWED_MIME_TYPES:
            return jsonify({
                "code": 415,
                "message": f"不支持的 Content-Type: {mime_base}",
            }), 415

        file.stream.seek(0, 2)
        file_size = file.stream.tell()
        file.stream.seek(0)

        if file_size == 0:
            return jsonify({"code": 400, "message": }), 400

        if file_size > MAX_FILE_SIZE_BYTES:
            return jsonify({
                "code": 413,
                "message": f"文件超过大小限制 ({MAX_FILE_SIZE_BYTES // (1024**3)} GB)",
            }), 413

        logger.debug(
            "文件校验通过: filename=%s, ext=%s, size=%d, mime=%s",
            filename, ext, file_size, mime_base,
        )
        return f(*args, **kwargs)
    return decorated

def require_json_body(f):
    
    @wraps(f)
    def decorated(*args, **kwargs):
        if not request.is_json:
            return jsonify({"code": 400, "message": }), 400
        data = request.get_json(silent=True)
        if data is None:
            return jsonify({"code": 400, "message": }), 400
        return f(*args, **kwargs)
    return decorated
