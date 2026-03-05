

import logging
import time
from typing import Dict, Any, Callable, Optional

from flask import Blueprint, request, jsonify, g

from app.models.data_export import (
    MODULE_ORDER,
    MODULE_PRODUCT,
    MODULE_USER,
    MODULE_TRANSACTION,
    MODULE_SORTABLE_COLUMNS,
    ALLOWED_SORT_ORDERS,
    ExportQuery,
)
from app.middleware.auth_middleware import require_admin
from app.middleware.rate_limit import rate_limit, RATE_LIMIT_ADMIN
from app.utils.schema_validator import (
    validate_or_raise,
    ADMIN_BATCH_EXPORT_SCHEMA,
    SchemaValidationError,
)

logger = logging.getLogger(__name__)

admin_export_bp = Blueprint("admin_export", __name__, url_prefix="/api/v1/admin/export")

def _get_service():
    from app.infrastructure.db import get_db_session
    from app.repositories.task_repo import ExportTaskRepository
    from app.infrastructure.storage_client import StorageClient
    from app.services.export_service import ExportService
    return ExportService(
        db_session=get_db_session(),
        task_repository=ExportTaskRepository(),
        storage_client=StorageClient(),
    )

def _get_data_repo():
    from app.infrastructure.db import get_db_session
    from app.repositories.export_repository import ExportDataRepository
    return ExportDataRepository(db_session=get_db_session())

def _validate_sort_params(module: str, sort_column: str, sort_order: str) -> Optional[str]:
    
    allowed_cols = MODULE_SORTABLE_COLUMNS.get(module, set())
    if sort_column not in allowed_cols:
        return f"列 {sort_column!r} 不允许用于模块 {module!r} 的排序"
    if sort_order.upper() not in ALLOWED_SORT_ORDERS:
        return f"非法排序方向: {sort_order}"
    return None

def handle_orders_export(
    sort_column: str,
    sort_order: str,
    filters: Dict[str, Any],
    requester_id: str,
    max_rows: int = 10000,
) -> Dict[str, Any]:
    err = _validate_sort_params(MODULE_ORDER, sort_column, sort_order)
    if err:
        return {"success": False, "module": MODULE_ORDER, "error": err}

    repo = _get_data_repo()
    query = ExportQuery(
        module=MODULE_ORDER,
        sort_column=sort_column,
        sort_order=sort_order.upper(),
        filter_conditions=filters,
        page_size=500,
        max_rows=max_rows,
        requester_id=requester_id,
    )
    try:
        rows, total = repo.fetch_with_dynamic_filters(query, filters)
    except Exception as e:
        logger.error("订单导出失败: error=%s", str(e))
        return {"success": False, "module": MODULE_ORDER, "error": str(e)}

    logger.info("订单导出完成: requester=%s, rows=%d, total=%d", requester_id, len(rows), total)
    return {"success": True, "module": MODULE_ORDER, "rows": len(rows), "total": total, "data": rows}

def handle_products_export(
    sort_column: str,
    sort_order: str,
    filters: Dict[str, Any],
    requester_id: str,
    max_rows: int = 10000,
) -> Dict[str, Any]:
    err = _validate_sort_params(MODULE_PRODUCT, sort_column, sort_order)
    if err:
        return {"success": False, "module": MODULE_PRODUCT, "error": err}

    repo = _get_data_repo()
    query = ExportQuery(
        module=MODULE_PRODUCT,
        sort_column=sort_column,
        sort_order=sort_order.upper(),
        filter_conditions=filters,
        page_size=200,
        max_rows=max_rows,
        requester_id=requester_id,
    )
    try:
        rows, total = repo.fetch_with_dynamic_filters(query, filters)
    except Exception as e:
        logger.error("商品导出失败: error=%s", str(e))
        return {"success": False, "module": MODULE_PRODUCT, "error": str(e)}

    logger.info("商品导出完成: requester=%s, rows=%d", requester_id, len(rows))
    return {"success": True, "module": MODULE_PRODUCT, "rows": len(rows), "total": total, "data": rows}

def handle_users_export(
    sort_column: str,
    sort_order: str,
    filters: Dict[str, Any],
    requester_id: str,
    max_rows: int = 10000,
) -> Dict[str, Any]:
    err = _validate_sort_params(MODULE_USER, sort_column, sort_order)
    if err:
        return {"success": False, "module": MODULE_USER, "error": err}

    repo = _get_data_repo()
    query = ExportQuery(
        module=MODULE_USER,
        sort_column=sort_column,
        sort_order=sort_order.upper(),
        filter_conditions=filters,
        page_size=200,
        max_rows=max_rows,
        requester_id=requester_id,
    )
    try:
        rows, total = repo.fetch_with_dynamic_filters(query, filters)
    except Exception as e:
        logger.error("用户导出失败: error=%s", str(e))
        return {"success": False, "module": MODULE_USER, "error": str(e)}

    logger.info("用户导出完成: requester=%s, rows=%d", requester_id, len(rows))
    return {"success": True, "module": MODULE_USER, "rows": len(rows), "total": total, "data": rows}

def handle_transactions_export(
    sort_column: str,
    sort_order: str,
    filters: Dict[str, Any],
    requester_id: str,
    max_rows: int = 10000,
) -> Dict[str, Any]:
    
    err = _validate_sort_params(MODULE_TRANSACTION, sort_column, sort_order)
    if err:
        return {"success": False, "module": MODULE_TRANSACTION, "error": err}

    repo = _get_data_repo()
    query = ExportQuery(
        module=MODULE_TRANSACTION,
        sort_column=sort_column,
        sort_order=sort_order.upper(),
        filter_conditions=filters,
        page_size=1000,
        max_rows=max_rows,
        requester_id=requester_id,
    )
    try:
        rows, total = repo.fetch_with_dynamic_filters(query, filters)
    except Exception as e:
        logger.error("交易导出失败: error=%s", str(e))
        return {"success": False, "module": MODULE_TRANSACTION, "error": str(e)}

    return {"success": True, "module": MODULE_TRANSACTION, "rows": len(rows), "total": total, "data": rows}

EXPORT_HANDLERS: Dict[str, Callable] = {
    MODULE_ORDER: handle_orders_export,
    MODULE_PRODUCT: handle_products_export,
    MODULE_USER: handle_users_export,
    MODULE_TRANSACTION: handle_transactions_export,
}

@admin_export_bp.route("/batch", methods=["POST"])
@require_admin
@rate_limit(RATE_LIMIT_ADMIN, key_prefix="admin_batch_export")
def batch_export():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    try:
        validate_or_raise(data, ADMIN_BATCH_EXPORT_SCHEMA)
    except SchemaValidationError as e:
        return jsonify({"code": 400, "message": str(e), "errors": e.errors}), 400

    requester_id = getattr(g, "current_user_id", "admin")
    exports_config = data.get("exports", [])
    results = []
    start_time = time.time()

    for export_item in exports_config:
        export_type = export_item.get("module", "")
        sort_column = export_item.get("sort_column", "id")
        sort_order = export_item.get("sort_order", "DESC").upper()
        filters = export_item.get("filter_conditions", {})
        max_rows = min(int(export_item.get("max_rows", 10000)), 50000)

        handler = EXPORT_HANDLERS.get(export_type)
        if not handler:
            results.append({
                "module": export_type,
                "success": False,
                "error": f"不支持的导出模块: {export_type}",
            })
            continue

        result = handler(
            sort_column=sort_column,
            sort_order=sort_order,
            filters=filters,
            requester_id=requester_id,
            max_rows=max_rows,
        )
        results.append(result)

    elapsed = round(time.time() - start_time, 3)
    success_count = sum(1 for r in results if r.get("success"))

    return jsonify({
        "code": 200,
        "elapsed_seconds": elapsed,
        "total": len(results),
        "success_count": success_count,
        "results": [
            {k: v for k, v in r.items() if k != "data"}
            for r in results
        ],
    }), 200

@admin_export_bp.route("/tasks", methods=["GET"])
@require_admin
def list_all_tasks():
    
    from app.repositories.task_repo import ExportTaskRepository
    from app.utils.pagination import parse_pagination_from_request

    pagination = parse_pagination_from_request(default_page_size=50)
    repo = ExportTaskRepository()

    tasks = repo.find_pending_tasks(limit=pagination.page_size)
    return jsonify({
        "code": 200,
        "page": pagination.page,
        "page_size": pagination.page_size,
        "items": [t.to_dict() for t in tasks],
    }), 200

@admin_export_bp.route("/tasks/<task_id>/cancel", methods=["POST"])
@require_admin
def cancel_task(task_id: str):
    
    from app.repositories.task_repo import ExportTaskRepository
    repo = ExportTaskRepository()
    cancelled = repo.cancel_task(task_id, reason="admin_cancelled")
    if not cancelled:
        return jsonify({"code": 404, "message": }), 404
    return jsonify({"code": 200, "message": , "task_id": task_id}), 200
