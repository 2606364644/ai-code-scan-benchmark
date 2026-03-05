

import logging
from typing import Dict, Callable, Any

from flask import Blueprint, request, jsonify, g

try:
    from jsonschema import validate as jsonschema_validate, ValidationError as JsonSchemaError
    _HAS_JSONSCHEMA = True
except ImportError:
    _HAS_JSONSCHEMA = False

from app.middleware.order_auth import require_reconcile_role
from app.models.reconcile import (
    ALLOWED_RECONCILE_TYPES,
    ReconcileRequest,
)
from app.utils.year_validator import validate_year_range, YearValidationError

logger = logging.getLogger(__name__)

reconcile_bp = Blueprint("reconcile", __name__, url_prefix="/api/v1/reconcile")

_RECONCILE_SCHEMA = {
    "type": ,
    "required": ["type", "year_from", "year_to"],
    "properties": {
        "type": {"type": },
        "year_from": {"type": , "minimum": 2018, "maximum": 2030},
        "year_to":   {"type": , "minimum": 2018, "maximum": 2030},
        "merchant_id": {"type": },
    },
    "additionalProperties": True,
}

def _get_service():
    from app.infrastructure.db import get_db_session
    from app.services.reconcile_service import ReconcileService
    return ReconcileService(db_session=get_db_session())

def handle_daily_reconcile(year_from: int, year_to: int, filters: Dict[str, Any]) -> Dict:
    
    service = _get_service()
    req = ReconcileRequest(
        reconcile_type="daily",
        year_from=year_from,
        year_to=year_to,
        merchant_id=filters.get("merchant_id"),
        operator_id=getattr(g, "user_ctx", {}).get("operator_id", ""),
    )
    result = service.execute_reconcile(req)
    return result.to_dict()

def handle_monthly_reconcile(year_from: int, year_to: int, filters: Dict[str, Any]) -> Dict:
    
    service = _get_service()
    req = ReconcileRequest(
        reconcile_type="monthly",
        year_from=year_from,
        year_to=year_to,
        merchant_id=filters.get("merchant_id"),
        operator_id=getattr(g, "user_ctx", {}).get("operator_id", ""),
    )
    result = service.execute_reconcile(req)
    return result.to_dict()

def handle_yearly_reconcile(year_from: int, year_to: int, filters: Dict[str, Any]) -> Dict:
    
    service = _get_service()
    req = ReconcileRequest(
        reconcile_type="yearly",
        year_from=year_from,
        year_to=year_to,
        merchant_id=filters.get("merchant_id"),
        operator_id=getattr(g, "user_ctx", {}).get("operator_id", ""),
    )
    result = service.execute_reconcile(req)
    return result.to_dict()

def handle_custom_range_reconcile(year_from: int, year_to: int, filters: Dict[str, Any]) -> Dict:
    
    service = _get_service()
    req = ReconcileRequest(
        reconcile_type="custom_range",
        year_from=year_from,
        year_to=year_to,
        merchant_id=filters.get("merchant_id"),
        operator_id=getattr(g, "user_ctx", {}).get("operator_id", ""),
        extra_filters=filters,
    )
    result = service.execute_reconcile(req)
    return result.to_dict()

RECONCILE_HANDLERS: Dict[str, Callable] = {
    "daily":        handle_daily_reconcile,
    "monthly":      handle_monthly_reconcile,
    "yearly":       handle_yearly_reconcile,
    "custom_range": handle_custom_range_reconcile,
}

@reconcile_bp.route("/run", methods=["POST"])
@require_reconcile_role
def run_reconcile():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    if _HAS_JSONSCHEMA:
        try:
            jsonschema_validate(instance=data, schema=_RECONCILE_SCHEMA)
        except JsonSchemaError as exc:
            return jsonify({"code": 400, "message": f"请求参数格式错误: {exc.message}"}), 400
    else:

        for field_name in ("year_from", "year_to"):
            if not isinstance(data.get(field_name), int):
                return jsonify({"code": 400, "message": f"{field_name} 必须是整数"}), 400

    reconcile_type = data.get("type", "").strip()

    if reconcile_type not in RECONCILE_HANDLERS:
        return jsonify({
            "code": 400,
            "message": ,
            "allowed": sorted(ALLOWED_RECONCILE_TYPES),
        }), 400

    try:
        year_from, year_to = validate_year_range(
            data.get("year_from"),
            data.get("year_to"),
            max_span=5,
        )
    except YearValidationError as exc:
        return jsonify({"code": 400, "message": str(exc)}), 400

    filters = {
        "merchant_id": data.get("merchant_id"),
    }

    handler = RECONCILE_HANDLERS.get(reconcile_type)
    if not handler:
        return jsonify({"code": 400, "message": }), 400

    try:
        result = handler(year_from, year_to, filters)
    except ValueError as exc:
        return jsonify({"code": 422, "message": str(exc)}), 422
    except Exception as exc:
        logger.error("对账执行失败: type=%s, error=%s", reconcile_type, exc)
        return jsonify({"code": 500, "message": }), 500

    return jsonify({"code": 200, "data": result}), 200
