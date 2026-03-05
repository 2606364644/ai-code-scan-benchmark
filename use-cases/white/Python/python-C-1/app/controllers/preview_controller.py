

import logging
from flask import Blueprint, request, jsonify

from app.services.render_service import RenderService, RenderError, ALLOWED_FILE_TYPES
from app.models.template import ALLOWED_TEMPLATE_CATEGORIES

logger = logging.getLogger(__name__)

preview_bp = Blueprint("preview", __name__, url_prefix="/api/v1/preview")

_PREVIEW_REQUEST_SCHEMA = {
    "type": ,
    "required": ["template_id"],
    "additionalProperties": False,
    "properties": {
        "template_id": {
            "type": ,
            "minLength": 1,
            "maxLength": 64,
        },
        "filename": {
            "type": ,

            "pattern": ,
        },
        "template_type": {
            "type": ,

            "enum": ["docx", "pdf", "html", "xlsx"],
        },
        "variables": {
            "type": ,
            "additionalProperties": True,
            "maxProperties": 50,
        },
        "category": {
            "type": ,
            "enum": list(ALLOWED_TEMPLATE_CATEGORIES),
        },
    },
}

def _validate_schema(data: dict, schema: dict) -> list:
    import re
    errors = []

    for field in schema.get("required", []):
        if field not in data:
            errors.append(f"缺少必填字段: {field!r}")

    properties = schema.get("properties", {})
    for key, value in data.items():
        if schema.get("additionalProperties") is False and key not in properties:
            errors.append(f"不允许的字段: {key!r}")
            continue

        if key not in properties:
            continue

        prop_schema = properties[key]
        expected_type = prop_schema.get("type")

        type_map = {"string": str, "object": dict, "array": list, "integer": int, "boolean": bool}
        if expected_type and expected_type in type_map:
            if not isinstance(value, type_map[expected_type]):
                errors.append(f"字段 {key!r} 类型错误，期望 {expected_type}")
                continue

        if isinstance(value, str):
            if "minLength" in prop_schema and len(value) < prop_schema["minLength"]:
                errors.append(f"字段 {key!r} 长度不足 {prop_schema['minLength']}")
            if "maxLength" in prop_schema and len(value) > prop_schema["maxLength"]:
                errors.append(f"字段 {key!r} 长度超过 {prop_schema['maxLength']}")
            if "pattern" in prop_schema:
                if not re.match(prop_schema["pattern"], value):
                    errors.append(f"字段 {key!r} 格式不合法")
            if "enum" in prop_schema and value not in prop_schema["enum"]:
                errors.append(
                    f"字段 {key!r} 值 {value!r} 不在允许列表: {prop_schema['enum']}"
                )

        if isinstance(value, dict):
            max_props = prop_schema.get("maxProperties")
            if max_props and len(value) > max_props:
                errors.append(f"字段 {key!r} 属性数量超过上限 {max_props}")

    return errors

def _get_render_service() -> RenderService:
    from app.repositories.template_repo import TemplateRepository
    return RenderService(template_repository=TemplateRepository())

@preview_bp.route("/", methods=["POST"])
def preview_template():
    if not request.is_json:
        return jsonify({"code": 400, "message": }), 400

    body = request.get_json(silent=True)
    if not isinstance(body, dict):
        return jsonify({"code": 400, "message": }), 400

    validation_errors = _validate_schema(body, _PREVIEW_REQUEST_SCHEMA)
    if validation_errors:
        return jsonify({
            "code": 422,
            "message": ,
            "errors": validation_errors,
        }), 422

    template_id = body["template_id"]
    variables = body.get("variables") or {}

    safe_variables = {}
    for k, v in variables.items():
        if isinstance(k, str) and isinstance(v, (str, int, float, bool)):
            safe_variables[k] = v

    requester_id = request.headers.get("X-User-ID", "anonymous")
    tenant_id = request.headers.get("X-Tenant-ID")

    service = _get_render_service()
    try:
        content = service.render_by_template_id(
            template_id=template_id,
            variables=safe_variables,
        )
    except RenderError as e:
        return jsonify({"code": 404, "message": str(e)}), 404
    except ValueError as e:
        return jsonify({"code": 422, "message": str(e)}), 422
    except Exception as e:
        logger.error("预览渲染异常: template_id=%s, error=%s", template_id, e)
        return jsonify({"code": 500, "message": }), 500

    if isinstance(content, str):
        return jsonify({
            "code": 200,
            "data": {
                "template_id": template_id,
                "content": content,
                "content_type": ,
            },
        }), 200
    else:
        return jsonify({
            "code": 200,
            "data": {
                "template_id": template_id,
                "content_length": len(content),
                "content_type": ,
                "preview_available": False,
                "message": ,
            },
        }), 200

@preview_bp.route("/<template_id>/variables", methods=["GET"])
def get_template_variables(template_id: str):
    if not template_id or len(template_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    service = _get_render_service()
    template_meta = service._template_repo.find_by_id(template_id)
    if not template_meta:
        return jsonify({"code": 404, "message": }), 404

    if template_meta.format != "html":
        return jsonify({
            "code": 200,
            "data": {"variables": [], "message": },
        }), 200

    return jsonify({
        "code": 200,
        "data": {
            "template_id": template_id,
            "format": template_meta.format,
            "variables": [],
        },
    }), 200
