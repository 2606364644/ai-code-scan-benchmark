

import uuid
import time
import logging

from flask import Blueprint, request, jsonify, g

from app.models.report_template import (
    ReportTemplate,
    TemplateVariable,
    ALLOWED_SOURCE_FORMATS,
    ALLOWED_TARGET_FORMATS,
    VALID_CONVERSION_PAIRS,
    TemplateStatus,
)
from app.middleware.file_auth import require_file_permission, ACTION_READ, ACTION_WRITE, ACTION_DELETE

logger = logging.getLogger(__name__)

template_bp = Blueprint("template", __name__, url_prefix="/api/v1/templates")

def _get_template_repo():
    from app.repositories.template_repository import TemplateRepository
    return TemplateRepository()

def _parse_variables(raw_vars: list) -> list:
    
    result = []
    allowed_types = {"string", "number", "date", "list"}
    for item in raw_vars:
        if not isinstance(item, dict):
            continue
        var_type = item.get("var_type", "string")
        if var_type not in allowed_types:
            var_type = "string"
        result.append(TemplateVariable(
            name=str(item.get("name", ""))[:64],
            label=str(item.get("label", ""))[:128],
            var_type=var_type,
            required=bool(item.get("required", False)),
            default_value=item.get("default_value"),
        ))
    return result

@template_bp.route("", methods=["POST"])
@require_file_permission(ACTION_WRITE)
def create_template():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    name = str(data.get("name", "")).strip()
    if not name:
        return jsonify({"code": 400, "message": }), 400

    source_format = str(data.get("source_format", "")).strip().lower()
    if source_format not in ALLOWED_SOURCE_FORMATS:
        return jsonify({
            "code": 400,
            "message": f"不支持的源格式: {source_format!r}",
            "allowed": sorted(ALLOWED_SOURCE_FORMATS),
        }), 400

    target_format = str(data.get("target_format", "pdf")).strip().lower()
    if target_format not in ALLOWED_TARGET_FORMATS:
        return jsonify({
            "code": 400,
            "message": f"不支持的目标格式: {target_format!r}",
            "allowed": sorted(ALLOWED_TARGET_FORMATS),
        }), 400

    if (source_format, target_format) not in VALID_CONVERSION_PAIRS:
        return jsonify({
            "code": 400,
            "message": f"不支持的转换组合: {source_format} -> {target_format}",
        }), 400

    storage_key = str(data.get("storage_key", "")).strip()
    variables_raw = data.get("variables", [])
    if not isinstance(variables_raw, list):
        variables_raw = []

    template = ReportTemplate(
        template_id=str(uuid.uuid4()),
        name=name[:128],
        source_format=source_format,
        target_format=target_format,
        storage_key=storage_key,
        description=str(data.get("description", ""))[:512],
        variables=_parse_variables(variables_raw),
        owner_id=g.user_id,
    )

    repo = _get_template_repo()
    repo.save(template)

    return jsonify({"code": 201, "data": template.to_dict()}), 201

@template_bp.route("", methods=["GET"])
@require_file_permission(ACTION_READ)
def list_templates():
    
    repo = _get_template_repo()
    templates = repo.find_by_owner(g.user_id)
    return jsonify({
        "code": 200,
        "data": [t.to_dict() for t in templates],
        "total": len(templates),
    }), 200

@template_bp.route("/<template_id>", methods=["GET"])
@require_file_permission(ACTION_READ)
def get_template(template_id: str):
    
    repo = _get_template_repo()
    tmpl = repo.find_by_id(template_id)
    if not tmpl:
        return jsonify({"code": 404, "message": }), 404
    return jsonify({"code": 200, "data": tmpl.to_dict()}), 200

@template_bp.route("/<template_id>", methods=["DELETE"])
@require_file_permission(ACTION_DELETE)
def delete_template(template_id: str):
    
    repo = _get_template_repo()
    success = repo.delete(template_id)
    if not success:
        return jsonify({"code": 404, "message": }), 404
    return jsonify({"code": 200, "message": }), 200
