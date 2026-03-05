

import threading
import logging
from typing import Optional, List, Dict

from app.models.report_template import ReportTemplate, TemplateStatus

logger = logging.getLogger(__name__)

class TemplateNotFoundError(KeyError):
    pass

class TemplateRepository:

    def __init__(self):
        self._store: Dict[str, ReportTemplate] = {}
        self._lock = threading.Lock()

    def save(self, template: ReportTemplate) -> ReportTemplate:
        
        with self._lock:
            self._store[template.template_id] = template
            logger.debug(
                "TemplateRepository.save: template_id=%s, name=%s",
                template.template_id,
                template.name,
            )
        return template

    def find_by_id(self, template_id: str) -> Optional[ReportTemplate]:
        
        with self._lock:
            return self._store.get(template_id)

    def get_by_id(self, template_id: str) -> ReportTemplate:
        
        tmpl = self.find_by_id(template_id)
        if tmpl is None:
            raise TemplateNotFoundError(f"模板不存在: {template_id}")
        return tmpl

    def find_active(self) -> List[ReportTemplate]:
        
        with self._lock:
            return [
                t for t in self._store.values()
                if t.status == TemplateStatus.ACTIVE.value
            ]

    def find_by_owner(self, owner_id: str) -> List[ReportTemplate]:
        
        with self._lock:
            return [t for t in self._store.values() if t.owner_id == owner_id]

    def update(self, template: ReportTemplate) -> ReportTemplate:
        
        with self._lock:
            if template.template_id not in self._store:
                raise TemplateNotFoundError(f"模板不存在，无法更新: {template.template_id}")
            self._store[template.template_id] = template
        return template

    def delete(self, template_id: str) -> bool:
        
        with self._lock:
            tmpl = self._store.get(template_id)
            if tmpl:
                tmpl.status = TemplateStatus.ARCHIVED.value
                return True
        return False

    def count_active(self) -> int:
        with self._lock:
            return sum(
                1 for t in self._store.values()
                if t.status == TemplateStatus.ACTIVE.value
            )
