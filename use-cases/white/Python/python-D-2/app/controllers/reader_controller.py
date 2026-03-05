

import logging
from flask import Blueprint, request, jsonify

from app.middleware.feed_auth import require_subscription_owner

logger = logging.getLogger(__name__)

reader_bp = Blueprint("reader", __name__, url_prefix="/api/v1/reader")

_MAX_PAGE_SIZE = 100
_DEFAULT_PAGE_SIZE = 20

def _parse_pagination(args: dict) -> tuple:
    
    try:
        page = max(1, int(args.get("page", 1)))
    except (ValueError, TypeError):
        page = 1
    try:
        page_size = min(_MAX_PAGE_SIZE, max(1, int(args.get("page_size", _DEFAULT_PAGE_SIZE))))
    except (ValueError, TypeError):
        page_size = _DEFAULT_PAGE_SIZE
    return page, page_size

@reader_bp.route("/items", methods=["GET"])
def list_items():
    user_id = request.args.get("user_id", "").strip()
    if not user_id or len(user_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    page, page_size = _parse_pagination(request.args)
    folder = request.args.get("folder", "").strip() or None
    only_unread = request.args.get("unread", "false").lower() == "true"

    from app.repositories.item_repo import FeedItemRepository
    from app.repositories.feed_repo import SubscriptionRepository

    sub_repo = SubscriptionRepository()
    item_repo = FeedItemRepository()

    subs = sub_repo.find_by_user(user_id)
    if folder:
        subs = [s for s in subs if s.folder == folder]

    source_ids = [s.feed_url for s in subs]
    if not source_ids:
        return jsonify({"code": 200, "data": [], "total": 0}), 200

    items, total = item_repo.find_by_sources(
        source_ids=source_ids,
        page=page,
        page_size=page_size,
        only_unread=only_unread,
    )
    return jsonify({
        "code": 200,
        "data": [i.to_dict() for i in items],
        "total": total,
        "page": page,
        "page_size": page_size,
    }), 200

@reader_bp.route("/items/<item_id>/read", methods=["POST"])
def mark_read(item_id: str):
    
    user_id = request.headers.get("X-User-ID", "").strip()
    if not user_id:
        return jsonify({"code": 401, "message": }), 401

    from app.repositories.item_repo import FeedItemRepository
    item_repo = FeedItemRepository()
    item = item_repo.find_by_id(item_id)
    if not item:
        return jsonify({"code": 404, "message": }), 404

    from app.repositories.feed_repo import SubscriptionRepository
    sub_repo = SubscriptionRepository()
    if not sub_repo.user_owns_source(user_id, item.source_id):
        return jsonify({"code": 403, "message": }), 403

    item_repo.mark_as_read(item_id)
    return jsonify({"code": 200, "message": }), 200

@reader_bp.route("/items/<item_id>/unread", methods=["POST"])
def mark_unread(item_id: str):
    
    user_id = request.headers.get("X-User-ID", "").strip()
    if not user_id:
        return jsonify({"code": 401, "message": }), 401

    from app.repositories.item_repo import FeedItemRepository
    item_repo = FeedItemRepository()
    item = item_repo.find_by_id(item_id)
    if not item:
        return jsonify({"code": 404, "message": }), 404

    from app.repositories.feed_repo import SubscriptionRepository
    sub_repo = SubscriptionRepository()
    if not sub_repo.user_owns_source(user_id, item.source_id):
        return jsonify({"code": 403, "message": }), 403

    item_repo.mark_as_unread(item_id)
    return jsonify({"code": 200, "message": }), 200

@reader_bp.route("/folders", methods=["GET"])
def list_folders():
    
    user_id = request.args.get("user_id", "").strip()
    if not user_id:
        return jsonify({"code": 400, "message": }), 400

    from app.repositories.feed_repo import SubscriptionRepository
    repo = SubscriptionRepository()
    subs = repo.find_by_user(user_id)
    folders = sorted({s.folder for s in subs if s.folder})
    return jsonify({"code": 200, "data": folders}), 200
