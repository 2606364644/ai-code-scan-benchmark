

import logging
from flask import Blueprint, request, jsonify

from app.repositories.category_repo import CategoryRepository
from app.models.template_category import validate_category_name, SYSTEM_CATEGORY_IDS

logger = logging.getLogger(__name__)

category_bp = Blueprint("category", __name__, url_prefix="/api/v1/categories")

ADMIN_ROLE = "admin"

def _get_repo() -> CategoryRepository:
    return CategoryRepository()

def _check_admin(request_headers) -> bool:
    
    role = request_headers.get("X-User-Role", "")
    return role == ADMIN_ROLE

@category_bp.route("/", methods=["GET"])
def list_categories():
    fmt = request.args.get("format", "flat")
    if fmt not in ("tree", "flat"):
        fmt = "flat"

    tenant_id = request.headers.get("X-Tenant-ID")
    repo = _get_repo()

    if fmt == "tree":
        trees = repo.build_tree(tenant_id=tenant_id)
        data = [t.to_dict() for t in trees]
    else:
        categories = repo.find_all(tenant_id=tenant_id)
        data = [c.to_dict() for c in categories]

    return jsonify({"code": 200, "data": data, "total": len(data)}), 200

@category_bp.route("/<category_id>", methods=["GET"])
def get_category(category_id: str):
    
    if not category_id or len(category_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    repo = _get_repo()
    cat = repo.find_by_id(category_id)
    if not cat:
        return jsonify({"code": 404, "message": }), 404

    return jsonify({"code": 200, "data": cat.to_dict()}), 200

@category_bp.route("/<category_id>/children", methods=["GET"])
def list_children(category_id: str):
    
    if not category_id or len(category_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    repo = _get_repo()
    parent = repo.find_by_id(category_id)
    if not parent:
        return jsonify({"code": 404, "message": }), 404

    children = repo.find_children(category_id)
    return jsonify({
        "code": 200,
        "data": [c.to_dict() for c in children],
        "total": len(children),
    }), 200

@category_bp.route("/", methods=["POST"])
def create_category():
    if not _check_admin(request.headers):
        return jsonify({"code": 403, "message": }), 403

    if not request.is_json:
        return jsonify({"code": 400, "message": }), 400

    body = request.get_json(silent=True) or {}

    name = body.get("name", "")
    display_name = body.get("display_name", "")

    if not name or not display_name:
        return jsonify({"code": 422, "message": }), 422

    valid, err = validate_category_name(name)
    if not valid:
        return jsonify({"code": 422, "message": f"分类名称格式非法: {err}"}), 422

    if len(display_name) > 64:
        return jsonify({"code": 422, "message": }), 422

    parent_id = body.get("parent_id")
    repo = _get_repo()

    depth = 0
    if parent_id:
        parent = repo.find_by_id(parent_id)
        if not parent:
            return jsonify({"code": 404, "message": }), 404
        if not parent.can_have_children():
            return jsonify({"code": 422, "message": }), 422
        depth = parent.depth + 1

    import uuid
    import time
    from app.models.template_category import TemplateCategory

    tenant_id = request.headers.get("X-Tenant-ID")
    operator_id = request.headers.get("X-User-ID", "admin")

    new_cat = TemplateCategory(
        category_id=f"cat-{uuid.uuid4().hex[:12]}",
        name=name,
        display_name=display_name,
        parent_id=parent_id,
        depth=depth,
        description=body.get("description", ""),
        sort_order=int(body.get("sort_order", 0)),
        is_system=False,
        is_enabled=True,
        tenant_id=tenant_id,
        created_by=operator_id,
    )

    try:
        saved = repo.save(new_cat)
    except ValueError as e:
        return jsonify({"code": 422, "message": str(e)}), 422

    logger.info("分类已创建: category_id=%s, name=%s, operator=%s", saved.category_id, name, operator_id)
    return jsonify({"code": 201, "data": saved.to_dict()}), 201

@category_bp.route("/<category_id>", methods=["DELETE"])
def delete_category(category_id: str):
    
    if not _check_admin(request.headers):
        return jsonify({"code": 403, "message": }), 403

    if not category_id or len(category_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    if category_id in SYSTEM_CATEGORY_IDS:
        return jsonify({"code": 403, "message": }), 403

    repo = _get_repo()
    try:
        deleted = repo.delete(category_id)
    except ValueError as e:
        return jsonify({"code": 422, "message": str(e)}), 422

    if not deleted:
        return jsonify({"code": 404, "message": }), 404

    operator_id = request.headers.get("X-User-ID", "admin")
    logger.info("分类已删除: category_id=%s, operator=%s", category_id, operator_id)
    return jsonify({"code": 200, "message": }), 200
