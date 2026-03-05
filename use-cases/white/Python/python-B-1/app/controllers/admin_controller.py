

import time
import logging
from flask import Blueprint, request, jsonify, g

from app.middleware.job_auth import require_admin_role

logger = logging.getLogger(__name__)

admin_bp = Blueprint("admin", __name__, url_prefix="/api/v1/admin")

def _get_task_repo():
    from app.repositories.task_repository import TranscodeTaskRepository
    return TranscodeTaskRepository()

def _get_media_repo():
    from app.repositories.media_repository import MediaRepository
    return MediaRepository()

@admin_bp.route("/tasks", methods=["GET"])
@require_admin_role
def list_all_tasks():
    repo = _get_task_repo()

    status_filter = request.args.get("status", "").strip()
    try:
        page = max(1, int(request.args.get("page", 1)))
        page_size = min(100, max(1, int(request.args.get("page_size", 20))))
    except ValueError:
        return jsonify({"code": 400, "message": }), 400

    allowed_statuses = {"queued", "processing", "done", "failed", "cancelled"}
    if status_filter and status_filter not in allowed_statuses:
        return jsonify({
            "code": 400,
            "message": f"不支持的状态过滤值: {status_filter}",
            "allowed": sorted(allowed_statuses),
        }), 400

    if status_filter:
        tasks = repo.find_by_status(status_filter)
    else:

        tasks = []
        for s in allowed_statuses:
            tasks.extend(repo.find_by_status(s))

    tasks.sort(key=lambda t: t.created_at, reverse=True)
    total = len(tasks)
    start = (page - 1) * page_size
    page_tasks = tasks[start: start + page_size]

    return jsonify({
        "code": 200,
        "data": {
            "total": total,
            "page": page,
            "page_size": page_size,
            "items": [
                {
                    "task_id": t.task_id,
                    "user_id": t.user_id,
                    "status": t.status,
                    "media_type": t.media_type,
                    "progress": t.progress,
                    "created_at": t.created_at,
                    "completed_at": t.completed_at,
                }
                for t in page_tasks
            ],
        },
    })

@admin_bp.route("/stats", methods=["GET"])
@require_admin_role
def get_stats():
    
    task_repo = _get_task_repo()
    media_repo = _get_media_repo()

    task_counts = task_repo.count_by_status()
    storage_stats = media_repo.get_storage_stats()

    stale_tasks = task_repo.find_stale_processing(max_age_seconds=3600)

    return jsonify({
        "code": 200,
        "data": {
            "tasks": task_counts,
            "storage": storage_stats,
            "stale_processing_count": len(stale_tasks),
            "timestamp": time.time(),
        },
    })

@admin_bp.route("/tasks/<task_id>/force-cancel", methods=["POST"])
@require_admin_role
def force_cancel_task(task_id: str):
    
    repo = _get_task_repo()
    task = repo.find_by_id(task_id)
    if task is None:
        return jsonify({"code": 404, "message": }), 404

    if task.status in ("done", "cancelled"):
        return jsonify({"code": 409, "message": f"任务已是终态: {task.status}"}), 409

    from app.models.media_task import TASK_STATUS_CANCELLED
    task.status = TASK_STATUS_CANCELLED
    task.error_message = f"管理员 {g.current_user_id} 强制取消"
    repo.update(task)

    logger.warning(
        "管理员强制取消任务: admin=%s, task_id=%s", g.current_user_id, task_id
    )
    return jsonify({"code": 200, "message": })

@admin_bp.route("/tasks/cleanup", methods=["POST"])
@require_admin_role
def cleanup_stale_tasks():
    
    repo = _get_task_repo()
    max_age = int(request.json.get("max_age_seconds", 3600)) if request.is_json else 3600
    max_age = max(300, min(86400, max_age))

    stale = repo.find_stale_processing(max_age_seconds=max_age)
    recovered = 0
    for task in stale:
        task.fail("任务超时，由管理员清理")
        repo.update(task)
        recovered += 1
        logger.warning("故障恢复: task_id=%s 已标记为 failed", task.task_id)

    return jsonify({
        "code": 200,
        "data": {"recovered_count": recovered},
    })
