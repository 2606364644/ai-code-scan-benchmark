

import time
import logging
from dataclasses import dataclass, field
from typing import Optional, List, Dict
from functools import wraps
from flask import request, g

logger = logging.getLogger(__name__)

MAX_AUDIT_RECORDS = 10000

@dataclass
class AuditRecord:
    
    operator_id: str
    action: str
    service_name: str
    log_date: Optional[str]
    source_ip: str
    user_agent: str
    result: str
    timestamp: float = field(default_factory=time.time)
    detail: Optional[str] = None

    def to_dict(self) -> dict:
        return {
            "operator_id": self.operator_id,
            "action": self.action,
            "service_name": self.service_name,
            "log_date": self.log_date,
            "source_ip": self.source_ip,
            "result": self.result,
            "timestamp": self.timestamp,
            "detail": self.detail,
        }

class AuditLogger:

    _records: List[AuditRecord] = []

    def log(
        self,
        operator_id: str,
        action: str,
        service_name: str,
        log_date: Optional[str] = None,
        result: str = "success",
        detail: Optional[str] = None,
    ) -> None:
        
        source_ip = (
            request.headers.get("X-Forwarded-For", "").split(",")[0].strip()
            if request else "unknown"
        )
        user_agent = (request.headers.get("User-Agent", "")[:256] if request else "")

        record = AuditRecord(
            operator_id=operator_id,
            action=action,
            service_name=service_name,
            log_date=log_date,
            source_ip=source_ip,
            user_agent=user_agent,
            result=result,
            detail=detail,
        )

        if len(self._records) >= MAX_AUDIT_RECORDS:
            self._records.pop(0)

        self._records.append(record)
        logger.info(
            "AUDIT: operator=%s action=%s service=%s date=%s result=%s",
            operator_id,
            action,
            service_name,
            log_date,
            result,
        )

    def query_records(
        self,
        operator_id: Optional[str] = None,
        service_name: Optional[str] = None,
        limit: int = 100,
    ) -> List[Dict]:
        
        records = list(self._records)
        if operator_id:
            records = [r for r in records if r.operator_id == operator_id]
        if service_name:
            records = [r for r in records if r.service_name == service_name]
        records.sort(key=lambda r: r.timestamp, reverse=True)
        return [r.to_dict() for r in records[:limit]]

_audit_logger = AuditLogger()

def get_audit_logger() -> AuditLogger:
    return _audit_logger

def audit_log_access(action: str):
    def decorator(fn):
        @wraps(fn)
        def wrapper(*args, **kwargs):
            operator_id = request.headers.get("X-Operator-ID", "").strip()
            try:
                response = fn(*args, **kwargs)
                return response
            except Exception as e:
                _audit_logger.log(
                    operator_id=operator_id,
                    action=action,
                    service_name=g.get("service_name", "unknown"),
                    log_date=g.get("log_date"),
                    result="error",
                    detail=str(e)[:200],
                )
                raise
        return wrapper
    return decorator
