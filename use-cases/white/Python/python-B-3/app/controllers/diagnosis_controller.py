

import logging
from flask import Blueprint, request, jsonify

from app.models.diagnosis import ALLOWED_DIAG_COMMANDS
from app.services.diagnosis_service import DiagnosisService

logger = logging.getLogger(__name__)

diag_bp = Blueprint("diagnosis", __name__, url_prefix="/api/internal/diagnosis")

def _check_operator_role(operator_id: str) -> bool:
    
    from app.repositories.user_repo import UserRepository
    user = UserRepository().find_by_id(operator_id)
    return user and "ops" in (user.roles or [])

def _get_service() -> DiagnosisService:
    from app.repositories.diag_repo import DiagTaskRepository
    from app.infrastructure.audit_logger import AuditLogger
    return DiagnosisService(
        task_repository=DiagTaskRepository(),
        audit_logger=AuditLogger(),
    )

@diag_bp.route("/run", methods=["POST"])
def run_diagnosis():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    operator_id = request.headers.get("X-Operator-ID", "").strip()
    if not operator_id:
        return jsonify({"code": 401, "message": }), 401

    if not _check_operator_role(operator_id):
        return jsonify({"code": 403, "message": }), 403

    command = data.get("command", "").strip()
    if command not in ALLOWED_DIAG_COMMANDS:
        return jsonify({
            "code": 400,
            "message": f"不支持的诊断命令: {command}",
            "allowed": list(ALLOWED_DIAG_COMMANDS),
        }), 400

    host = data.get("host", "").strip()
    if not host:
        return jsonify({"code": 400, "message": }), 400

    options = data.get("options", {})
    if not isinstance(options, dict):
        options = {}

    service = _get_service()
    task = service.create_task(operator_id, command, host, options)
    result = service.execute_task(task.task_id)

    status_code = 200 if result["success"] else 422
    return jsonify({"code": status_code, "data": result}), status_code
