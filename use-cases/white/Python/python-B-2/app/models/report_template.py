

import time
from dataclasses import dataclass, field
from typing import Optional, Dict, Any, List
from enum import Enum

class TemplateFormat(str, Enum):
    DOCX = "docx"
    XLSX = "xlsx"
    PPTX = "pptx"
    ODT = "odt"
    HTML = "html"

class TemplateStatus(str, Enum):
    ACTIVE = "active"
    ARCHIVED = "archived"
    DRAFT = "draft"

ALLOWED_SOURCE_FORMATS = {f.value for f in TemplateFormat}

ALLOWED_TARGET_FORMATS = {"pdf"}

VALID_CONVERSION_PAIRS = {
    ("docx", "pdf"),
    ("xlsx", "pdf"),
    ("pptx", "pdf"),
    ("html", "pdf"),
    ("odt", "pdf"),
}

@dataclass
class TemplateVariable:
    
    name: str
    label: str
    var_type: str = "string"
    required: bool = False
    default_value: Optional[str] = None

@dataclass
class ReportTemplate:
    
    template_id: str
    name: str
    source_format: str
    target_format: str = "pdf"
    storage_key: str = ""
    description: str = ""
    variables: List[TemplateVariable] = field(default_factory=list)
    status: str = TemplateStatus.ACTIVE.value
    owner_id: str = ""
    created_at: float = field(default_factory=time.time)
    updated_at: float = field(default_factory=time.time)
    metadata: Dict[str, Any] = field(default_factory=dict)

    def to_dict(self) -> Dict[str, Any]:
        return {
            "template_id": self.template_id,
            "name": self.name,
            "source_format": self.source_format,
            "target_format": self.target_format,
            "description": self.description,
            "status": self.status,
            "owner_id": self.owner_id,
            "created_at": self.created_at,
            "updated_at": self.updated_at,
        }

    def is_valid_conversion(self) -> bool:
        return (self.source_format, self.target_format) in VALID_CONVERSION_PAIRS
