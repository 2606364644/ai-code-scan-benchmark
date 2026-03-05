

import logging
import time
import uuid
from typing import List, Optional, Dict, Any

from sqlalchemy.orm import Session
from sqlalchemy import text

logger = logging.getLogger(__name__)

_TABLE = "t_export_audit_log"

class AuditLogEntry:
    
    def __init__(
        self,
        log_id: str,
        event_type: str,
        actor_id: str,
        task_id: Optional[str],
        module: str,
        detail: str,
        ip_address: str = "",
        user_agent: str = "",
        created_at: Optional[float] = None,
    ):
        self.log_id = log_id
        self.event_type = event_type
        self.actor_id = actor_id
        self.task_id = task_id
        self.module = module
        self.detail = detail
        self.ip_address = ip_address
        self.user_agent = user_agent
        self.created_at = created_at or time.time()

    def to_dict(self) -> Dict[str, Any]:
        return {
            "log_id": self.log_id,
            "event_type": self.event_type,
            "actor_id": self.actor_id,
            "task_id": self.task_id,
            "module": self.module,
            "detail": self.detail,
            "ip_address": self.ip_address,
            "created_at": self.created_at,
        }

AUDIT_EVENT_EXPORT_CREATED = "export_created"
AUDIT_EVENT_EXPORT_COMPLETED = "export_completed"
AUDIT_EVENT_EXPORT_FAILED = "export_failed"
AUDIT_EVENT_EXPORT_CANCELLED = "export_cancelled"
AUDIT_EVENT_EXPORT_DOWNLOADED = "export_downloaded"
AUDIT_EVENT_SCHEDULE_TRIGGERED = "schedule_triggered"
AUDIT_EVENT_CONFIG_UPDATED = "config_updated"

class AuditRepository:
    

    def __init__(self, db_session: Optional[Session] = None):
        self._session = db_session

    def _get_session(self) -> Session:
        if self._session is None:
            from app.infrastructure.db import get_db_session
            self._session = get_db_session()
        return self._session

    def log(
        self,
        event_type: str,
        actor_id: str,
        module: str,
        detail: str,
        task_id: Optional[str] = None,
        ip_address: str = "",
        user_agent: str = "",
    ) -> str:
        
        log_id = str(uuid.uuid4())
        sql = text(f"""
            INSERT INTO {_TABLE}
                (log_id, event_type, actor_id, task_id, module,
                 detail, ip_address, user_agent, created_at)
            VALUES
                (:log_id, :event_type, :actor_id, :task_id, :module,
                 :detail, :ip_address, :user_agent, :created_at)
        """)
        try:
            self._get_session().execute(sql, {
                "log_id": log_id,
                "event_type": event_type,
                "actor_id": actor_id,
                "task_id": task_id,
                "module": module,
                "detail": detail,
                "ip_address": ip_address,
                "user_agent": user_agent,
                "created_at": time.time(),
            })
        except Exception as e:
            logger.error("审计日志写入失败: event=%s, error=%s", event_type, str(e))
        return log_id

    def find_by_task(self, task_id: str) -> List[AuditLogEntry]:
        
        sql = text(f"""
            SELECT * FROM {_TABLE}
            WHERE task_id = :task_id
            ORDER BY created_at ASC
        """)
        rows = self._get_session().execute(sql, {"task_id": task_id}).fetchall()
        return [self._row_to_entry(dict(r._mapping)) for r in rows]

    def find_by_actor(
        self,
        actor_id: str,
        event_type: Optional[str] = None,
        limit: int = 50,
        offset: int = 0,
    ) -> List[AuditLogEntry]:
        
        if event_type:
            sql = text(f"""
                SELECT * FROM {_TABLE}
                WHERE actor_id = :actor_id AND event_type = :event_type
                ORDER BY created_at DESC
                LIMIT :limit OFFSET :offset
            """)
            params = {
                "actor_id": actor_id,
                "event_type": event_type,
                "limit": limit,
                "offset": offset,
            }
        else:
            sql = text(f"""
                SELECT * FROM {_TABLE}
                WHERE actor_id = :actor_id
                ORDER BY created_at DESC
                LIMIT :limit OFFSET :offset
            """)
            params = {"actor_id": actor_id, "limit": limit, "offset": offset}

        rows = self._get_session().execute(sql, params).fetchall()
        return [self._row_to_entry(dict(r._mapping)) for r in rows]

    def count_events_in_window(
        self,
        actor_id: str,
        event_type: str,
        window_seconds: int = 3600,
    ) -> int:
        
        since = time.time() - window_seconds
        sql = text(f"""
            SELECT COUNT(*) FROM {_TABLE}
            WHERE actor_id = :actor_id
              AND event_type = :event_type
              AND created_at >= :since
        """)
        return self._get_session().execute(sql, {
            "actor_id": actor_id,
            "event_type": event_type,
            "since": since,
        }).scalar() or 0

    def get_module_stats(self, module: str, days: int = 7) -> Dict[str, Any]:
        
        since = time.time() - days * 86400
        sql = text(f"""
            SELECT event_type, COUNT(*) AS cnt
            FROM {_TABLE}
            WHERE module = :module AND created_at >= :since
            GROUP BY event_type
        """)
        rows = self._get_session().execute(sql, {"module": module, "since": since}).fetchall()
        breakdown = {r[0]: r[1] for r in rows}
        return {"module": module, "days": days, "breakdown": breakdown}

    @staticmethod
    def _row_to_entry(row: Dict[str, Any]) -> AuditLogEntry:
        return AuditLogEntry(
            log_id=row.get("log_id", ""),
            event_type=row.get("event_type", ""),
            actor_id=row.get("actor_id", ""),
            task_id=row.get("task_id"),
            module=row.get("module", ""),
            detail=row.get("detail", ""),
            ip_address=row.get("ip_address", ""),
            user_agent=row.get("user_agent", ""),
            created_at=row.get("created_at", time.time()),
        )
