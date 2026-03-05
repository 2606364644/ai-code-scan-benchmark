

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict

TEMPLATE_CATEGORY_CONTRACT = "contract"
TEMPLATE_CATEGORY_INVOICE = "invoice"
TEMPLATE_CATEGORY_REPORT = "report"
TEMPLATE_CATEGORY_LETTER = "letter"
TEMPLATE_CATEGORY_HR = "hr"

ALLOWED_TEMPLATE_CATEGORIES = {
    TEMPLATE_CATEGORY_CONTRACT,
    TEMPLATE_CATEGORY_INVOICE,
    TEMPLATE_CATEGORY_REPORT,
    TEMPLATE_CATEGORY_LETTER,
    TEMPLATE_CATEGORY_HR,
}

TEMPLATE_FORMAT_DOCX = "docx"
TEMPLATE_FORMAT_PDF = "pdf"
TEMPLATE_FORMAT_XLSX = "xlsx"

ALLOWED_TEMPLATE_FORMATS = {
    TEMPLATE_FORMAT_DOCX,
    TEMPLATE_FORMAT_PDF,
    TEMPLATE_FORMAT_XLSX,
}

@dataclass
class DocumentTemplate:
    
    template_id: str
    name: str
    category: str
    format: str
    file_name: str
    description: Optional[str] = None
    version: str = "1.0"
    is_public: bool = True
    tenant_id: Optional[str] = None
    created_by: Optional[str] = None
    created_at: float = field(default_factory=time.time)
    updated_at: float = field(default_factory=time.time)
    download_count: int = 0
    tags: List[str] = field(default_factory=list)
    metadata: Dict = field(default_factory=dict)

    def to_dict(self) -> dict:
        return {
            "template_id": self.template_id,
            "name": self.name,
            "category": self.category,
            "format": self.format,
            "file_name": self.file_name,
            "description": self.description,
            "version": self.version,
            "is_public": self.is_public,
            "download_count": self.download_count,
        }
