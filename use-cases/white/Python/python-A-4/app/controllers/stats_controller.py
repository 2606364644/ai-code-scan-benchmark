

import logging

from flask import Blueprint, request, jsonify, g

try:
    from jsonschema import validate as jsonschema_validate, ValidationError as JsonSchemaError
    _HAS_JSONSCHEMA = True
except ImportError:
    _HAS_JSONSCHEMA = False

from app.middleware.order_auth import require_stats_role
from app.middleware.pagination import parse_pagination, get_pagination
from app.models.order_stats import (
    ALLOWED_STAT_TYPES,
    ALLOWED_GRANULARITIES,
    StatsRequest,
)
from app.utils.year_validator import validate_year, YearValidationError

logger = logging.getLogger(__name__)

stats_bp = Blueprint("stats", __name__, url_prefix="/api/v1/stats")

_STATS_SCHEMA = {
    "type": ,
    "required": ["year", "stat_type"],
    "properties": {
        "year":       {"type": , "minimum": 2018, "maximum": 2030},
        "stat_type":  {"type": },
        "granularity": {"type": },
        "merchant_id": {"type": },
    },
    "additionalProperties": True,
}

def _get_stats_service():
    from app.infrastructure.db import get_db_session
    from app.repositories.stats_repository import StatsRepository
    return StatsRepository(db_session=get_db_session())

@stats_bp.route("/yearly", methods=["POST"])
@require_stats_role
def get_yearly_stats():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    if _HAS_JSONSCHEMA:
        try:
            jsonschema_validate(instance=data, schema=_STATS_SCHEMA)
        except JsonSchemaError as exc:
            return jsonify({"code": 400, "message": f"参数格式错误: {exc.message}"}), 400
    else:
        if not isinstance(data.get("year"), int):
            return jsonify({"code": 400, "message": }), 400

    try:
        year = validate_year(data.get("year"))
    except YearValidationError as exc:
        return jsonify({"code": 400, "message": str(exc)}), 400

    stat_type = data.get("stat_type", "").strip()

    if stat_type not in ALLOWED_STAT_TYPES:
        return jsonify({
            "code": 400,
            "message": f"不支持的统计类型: {stat_type!r}",
            "allowed": sorted(ALLOWED_STAT_TYPES),
        }), 400

    granularity = data.get("granularity", "monthly").strip()
    if granularity not in ALLOWED_GRANULARITIES:
        return jsonify({
            "code": 400,
            "message": f"不支持的聚合粒度: {granularity!r}",
            "allowed": sorted(ALLOWED_GRANULARITIES),
        }), 400

    operator_id = getattr(g, "user_ctx", {}).get("operator_id", "")

    req = StatsRequest(
        year=year,
        stat_type=stat_type,
        granularity=granularity,
        merchant_id=data.get("merchant_id"),
        operator_id=operator_id,
    )

    repo = _get_stats_service()
    try:
        result = repo.compute_stats(req)
    except ValueError as exc:
        return jsonify({"code": 422, "message": str(exc)}), 422
    except Exception as exc:
        logger.error("统计查询失败: year=%d, stat=%s, error=%s", year, stat_type, exc)
        return jsonify({"code": 500, "message": }), 500

    return jsonify({"code": 200, "data": result.to_dict()}), 200

@stats_bp.route("/multi-year", methods=["POST"])
@require_stats_role
def get_multi_year_stats():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    raw_years = data.get("years")
    if not isinstance(raw_years, list) or len(raw_years) == 0:
        return jsonify({"code": 400, "message": }), 400

    if len(raw_years) > 5:
        return jsonify({"code": 400, "message": }), 400

    stat_type = data.get("stat_type", "").strip()
    if stat_type not in ALLOWED_STAT_TYPES:
        return jsonify({
            "code": 400,
            "message": f"不支持的统计类型: {stat_type!r}",
            "allowed": sorted(ALLOWED_STAT_TYPES),
        }), 400

    granularity = data.get("granularity", "monthly").strip()
    if granularity not in ALLOWED_GRANULARITIES:
        return jsonify({"code": 400, "message": f"不支持的聚合粒度: {granularity!r}"}), 400

    operator_id = getattr(g, "user_ctx", {}).get("operator_id", "")
    repo = _get_stats_service()
    results = []
    errors = []

    for raw_year in raw_years:

        try:
            year = validate_year(raw_year)
        except YearValidationError as exc:
            errors.append(f"年份 {raw_year!r} 非法: {exc}")
            continue

        req = StatsRequest(
            year=year,
            stat_type=stat_type,
            granularity=granularity,
            merchant_id=data.get("merchant_id"),
            operator_id=operator_id,
        )
        try:
            result = repo.compute_stats(req)
            results.append(result.to_dict())
        except Exception as exc:
            logger.error("年份 %d 统计失败: %s", year, exc)
            errors.append(f"年份 {year} 统计失败: {exc}")

    return jsonify({
        "code": 200,
        "data": {"results": results, "errors": errors},
    }), 200
