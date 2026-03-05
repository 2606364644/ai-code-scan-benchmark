

import uuid
import logging
from flask import Blueprint, request, jsonify

from app.models.feed_source import (
    FeedSource,
    ALLOWED_FEED_TYPES,
    MIN_FETCH_INTERVAL_MINUTES,
    MAX_FETCH_INTERVAL_MINUTES,
)
from app.services.feed_fetcher_service import FeedFetcherService

logger = logging.getLogger(__name__)

feed_bp = Blueprint("feed", __name__, url_prefix="/api/v1/feeds")

def _get_service() -> FeedFetcherService:
    from app.repositories.feed_repo import FeedSourceRepository, FeedItemRepository
    return FeedFetcherService(
        source_repository=FeedSourceRepository(),
        item_repository=FeedItemRepository(),
    )

@feed_bp.route("/sources", methods=["POST"])
def add_feed_source():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    required_fields = ["owner_id", "name", "feed_url"]
    missing = [f for f in required_fields if not data.get(f)]
    if missing:
        return jsonify({"code": 400, "message": f"缺少必填字段: {missing}"}), 400

    feed_type = data.get("feed_type", "rss")
    if feed_type not in ALLOWED_FEED_TYPES:
        return jsonify({"code": 400, "message": f"不支持的 Feed 类型: {feed_type}"}), 400

    fetch_interval = int(data.get("fetch_interval_minutes", 60))
    if not (MIN_FETCH_INTERVAL_MINUTES <= fetch_interval <= MAX_FETCH_INTERVAL_MINUTES):
        return jsonify({
            "code": 400,
            "message": f"拉取间隔须在 {MIN_FETCH_INTERVAL_MINUTES}~{MAX_FETCH_INTERVAL_MINUTES} 分钟之间",
        }), 400

    source = FeedSource(
        source_id=str(uuid.uuid4()),
        owner_id=data["owner_id"],
        name=data["name"].strip(),
        feed_url=data["feed_url"].strip(),
        feed_type=feed_type,
        fetch_interval_minutes=fetch_interval,
        max_items=min(int(data.get("max_items", 100)), 500),
        category_tags=data.get("category_tags", []),
    )

    from app.repositories.feed_repo import FeedSourceRepository
    repo = FeedSourceRepository()
    repo.save(source)

    logger.info("订阅源添加成功: id=%s, owner=%s", source.source_id, source.owner_id)
    return jsonify({
        "code": 200,
        "data": {
            "source_id": source.source_id,
            "name": source.name,
            "feed_url": source.feed_url,
            "status": source.status,
        },
    }), 201

@feed_bp.route("/sources/<source_id>/fetch", methods=["POST"])
def manual_fetch(source_id: str):
    from app.repositories.feed_repo import FeedSourceRepository
    repo = FeedSourceRepository()
    source = repo.find_by_id(source_id)
    if not source:
        return jsonify({"code": 404, "message": }), 404

    owner_id = request.headers.get("X-Owner-ID", "")
    if source.owner_id != owner_id:
        return jsonify({"code": 403, "message": }), 403

    service = _get_service()
    result = service.fetch_source(source)

    return jsonify({"code": 200, "data": result}), 200
