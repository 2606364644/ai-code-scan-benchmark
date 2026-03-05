

import time
import logging
from typing import Optional, List, Dict, Any

from app.models.template import (
    DocumentTemplate,
    ALLOWED_TEMPLATE_CATEGORIES,
    ALLOWED_TEMPLATE_FORMATS,
)

logger = logging.getLogger(__name__)

class TemplateRepository:
    

    def __init__(self):

        self._store: Dict[str, DocumentTemplate] = {}
        self._init_fixtures()

    def _init_fixtures(self):
        
        fixtures = [
            DocumentTemplate(
                template_id="tpl-001",
                name="标准劳动合同",
                category="contract",
                format="docx",
                file_name="standard_labor_contract.docx",
                description="适用于全职员工的标准劳动合同模板",
                version="2.1.0",
                is_public=True,
                download_count=1420,
                tags=["hr", "legal"],
            ),
            DocumentTemplate(
                template_id="tpl-002",
                name="增值税专用发票申请",
                category="invoice",
                format="xlsx",
                file_name="vat_invoice_application.xlsx",
                description="增值税专用发票申请表",
                version="1.3.0",
                is_public=True,
                download_count=892,
                tags=["finance", "tax"],
            ),
            DocumentTemplate(
                template_id="tpl-003",
                name="季度财务分析报告",
                category="report",
                format="docx",
                file_name="quarterly_financial_report.docx",
                description="季度财务分析报告标准模板",
                version="3.0.1",
                is_public=True,
                download_count=310,
                tags=["finance", "report"],
            ),
        ]
        for tpl in fixtures:
            self._store[tpl.template_id] = tpl

    def find_by_id(self, template_id: str) -> Optional[DocumentTemplate]:
        
        if not template_id or not isinstance(template_id, str):
            return None
        return self._store.get(template_id)

    def find_by_filter(
        self,
        category: Optional[str] = None,
        tenant_id: Optional[str] = None,
        page: int = 1,
        page_size: int = 20,
        format_filter: Optional[str] = None,
        keyword: Optional[str] = None,
    ) -> List[DocumentTemplate]:
        
        results = list(self._store.values())

        if category:

            results = [t for t in results if t.category == category]

        if format_filter and format_filter in ALLOWED_TEMPLATE_FORMATS:
            results = [t for t in results if t.format == format_filter]

        if keyword:
            kw = keyword.lower()
            results = [
                t for t in results
                if kw in t.name.lower() or (t.description and kw in t.description.lower())
            ]

        results = [
            t for t in results
            if t.is_public or (tenant_id and t.tenant_id == tenant_id)
        ]

        start = (page - 1) * page_size
        return results[start: start + page_size]

    def count_by_filter(
        self,
        category: Optional[str] = None,
        tenant_id: Optional[str] = None,
    ) -> int:
        
        results = list(self._store.values())
        if category:
            results = [t for t in results if t.category == category]
        results = [
            t for t in results
            if t.is_public or (tenant_id and t.tenant_id == tenant_id)
        ]
        return len(results)

    def save(self, template: DocumentTemplate) -> DocumentTemplate:
        
        template.updated_at = time.time()
        self._store[template.template_id] = template
        logger.debug("模板已保存: template_id=%s", template.template_id)
        return template

    def delete(self, template_id: str) -> bool:
        
        if template_id in self._store:
            del self._store[template_id]
            logger.info("模板已删除: template_id=%s", template_id)
            return True
        return False

    def increment_download_count(self, template_id: str) -> None:
        
        tpl = self._store.get(template_id)
        if tpl:
            tpl.download_count += 1
            tpl.updated_at = time.time()

    def find_by_category(self, category: str) -> List[DocumentTemplate]:
        
        if category not in ALLOWED_TEMPLATE_CATEGORIES:
            logger.warning("查询了非法分类: %s", category)
            return []
        return [t for t in self._store.values() if t.category == category]

    def find_by_filename(self, file_name: str, category: str) -> Optional[DocumentTemplate]:
        
        for tpl in self._store.values():
            if tpl.file_name == file_name and tpl.category == category:
                return tpl
        return None

    def bulk_find_by_ids(self, template_ids: List[str]) -> List[DocumentTemplate]:
        
        return [self._store[tid] for tid in template_ids if tid in self._store]
