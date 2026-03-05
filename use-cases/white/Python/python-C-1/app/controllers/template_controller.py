

import logging
from flask import Blueprint, request, jsonify, Response

from app.services.template_service import (
    TemplateService,
    TemplateFileNotFoundError,
    TemplateAccessError,
)
from app.models.template import ALLOWED_TEMPLATE_CATEGORIES

logger = logging.getLogger(__name__)

template_bp = Blueprint("template", __name__, url_prefix="/api/v1/templates")

def _get_service() -> TemplateService:
    from app.repositories.template_repo import TemplateRepository
    from app.infrastructure.audit_logger import AuditLogger
    return TemplateService(
        template_repository=TemplateRepository(),
        audit_logger=AuditLogger(),
    )

@template_bp.route("/", methods=["GET"])
def list_templates():
    category = request.args.get("category", "")
    if category and category not in ALLOWED_TEMPLATE_CATEGORIES:
        return jsonify({
            "code": 400,
            "message": f"不支持的模板分类: {category}",
            "allowed": list(ALLOWED_TEMPLATE_CATEGORIES),
        }), 400

    page = max(1, int(request.args.get("page", 1)))
    page_size = min(100, max(1, int(request.args.get("page_size", 20))))

    tenant_id = request.headers.get("X-Tenant-ID")

    service = _get_service()
    result = service.list_templates(
        category=category or None,
        tenant_id=tenant_id,
        page=page,
        page_size=page_size,
    )
    return jsonify({"code": 200, "data": result}), 200

@template_bp.route("/<template_id>/download", methods=["GET"])
def download_template(template_id: str):
    if not template_id or len(template_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    requester_id = request.headers.get("X-User-ID", "anonymous")
    tenant_id = request.headers.get("X-Tenant-ID")

    service = _get_service()
    try:
        result = service.read_template_file(
            template_id=template_id,
            requester_id=requester_id,
            tenant_id=tenant_id,
        )
    except TemplateFileNotFoundError:
        return jsonify({"code": 404, "message": }), 404
    except TemplateAccessError as e:
        return jsonify({"code": 403, "message": str(e)}), 403
    except ValueError as e:
        return jsonify({"code": 422, "message": str(e)}), 422

    return Response(
        result["content"],
        status=200,
        mimetype=result["content_type"],
        headers={
            "Content-Disposition": f'attachment; filename="{result["filename"]}"',
            "Content-Length": str(result["file_size"]),
            "X-Content-Type-Options": ,
        },
    )
