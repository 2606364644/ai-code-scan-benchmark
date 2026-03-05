

import logging
import uuid
from flask import Blueprint, request, jsonify

from app.models.feed_subscription import FeedSubscription
from app.utils.url_normalizer import normalize_url

logger = logging.getLogger(__name__)

subscription_bp = Blueprint("subscription", __name__, url_prefix="/api/v1/subscriptions")

_CREATE_SCHEMA = {
    "type": ,
    "required": ["user_id", "feed_url"],
    "additionalProperties": False,
    "properties": {
        "user_id": {"type": , "minLength": 1, "maxLength": 64},
        "feed_url": {
            "type": ,
            "format": ,
            "minLength": 10,
            "maxLength": 2048,
        },
        "label": {"type": , "maxLength": 128},
        "folder": {"type": , "maxLength": 64},
        "notify_on_update": {"type": },
    },
}

def _validate_schema(data: dict, schema: dict) -> list:
    
    errors = []
    for field in schema.get("required", []):
        if field not in data or data[field] is None:
            errors.append(f"缺少必填字段: {field}")

    props = schema.get("properties", {})
    for key, val in data.items():
        if schema.get("additionalProperties") is False and key not in props:
            errors.append(f"不允许的字段: {key}")
            continue
        rule = props.get(key, {})
        if rule.get("type") == "string" and not isinstance(val, str):
            errors.append(f"{key} 必须是字符串")
        if isinstance(val, str):
            if "minLength" in rule and len(val) < rule["minLength"]:
                errors.append(f"{key} 长度不足 {rule['minLength']}")
            if "maxLength" in rule and len(val) > rule["maxLength"]:
                errors.append(f"{key} 超过最大长度 {rule['maxLength']}")
            if rule.get("format") == "uri" and not val.startswith(("http://", "https://")):
                errors.append(f"{key} 必须是有效的 http/https URI")
    return errors

@subscription_bp.route("", methods=["POST"])
def create_subscription():
    data = request.get_json(silent=True)
    if not isinstance(data, dict):
        return jsonify({"code": 400, "message": }), 400

    errors = _validate_schema(data, _CREATE_SCHEMA)
    if errors:
        return jsonify({"code": 400, "message": , "errors": errors}), 400

    normalized_url, norm_err = normalize_url(data["feed_url"])
    if norm_err:
        return jsonify({"code": 400, "message": f"URL 规范化失败: {norm_err}"}), 400

    from app.repositories.feed_repo import SubscriptionRepository
    repo = SubscriptionRepository()

    if repo.exists(data["user_id"], normalized_url):
        return jsonify({"code": 409, "message": }), 409

    sub = FeedSubscription(
        sub_id=str(uuid.uuid4()),
        user_id=data["user_id"],
        feed_url=normalized_url,
        label=data.get("label", ""),
        folder=data.get("folder", "default"),
        notify_on_update=bool(data.get("notify_on_update", False)),
    )
    repo.save(sub)

    logger.info("订阅创建成功: sub_id=%s, user=%s", sub.sub_id, sub.user_id)
    return jsonify({"code": 201, "data": {"sub_id": sub.sub_id, "feed_url": sub.feed_url}}), 201

@subscription_bp.route("/<sub_id>", methods=["DELETE"])
def delete_subscription(sub_id: str):
    
    user_id = request.headers.get("X-User-ID", "")
    from app.repositories.feed_repo import SubscriptionRepository
    repo = SubscriptionRepository()
    sub = repo.find_by_id(sub_id)
    if not sub:
        return jsonify({"code": 404, "message": }), 404
    if sub.user_id != user_id:
        return jsonify({"code": 403, "message": }), 403
    repo.delete(sub_id)
    return jsonify({"code": 200, "message": }), 200

@subscription_bp.route("", methods=["GET"])
def list_subscriptions():
    
    user_id = request.args.get("user_id", "").strip()
    if not user_id:
        return jsonify({"code": 400, "message": }), 400
    from app.repositories.feed_repo import SubscriptionRepository
    repo = SubscriptionRepository()
    subs = repo.find_by_user(user_id)
    return jsonify({"code": 200, "data": [s.to_dict() for s in subs]}), 200
