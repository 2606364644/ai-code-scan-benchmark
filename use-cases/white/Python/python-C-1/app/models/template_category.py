

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict

MAX_CATEGORY_DEPTH = 3

CATEGORY_NAME_MAX_LEN = 64

SYSTEM_CATEGORY_IDS = frozenset({
    "contract",
    "invoice",
    "report",
    "letter",
    "hr",
})

@dataclass
class TemplateCategory:
    
    category_id: str
    name: str
    display_name: str
    parent_id: Optional[str] = None
    depth: int = 0
    icon: Optional[str] = None
    description: Optional[str] = None
    sort_order: int = 0
    is_system: bool = False
    is_enabled: bool = True
    tenant_id: Optional[str] = None
    created_by: Optional[str] = None
    created_at: float = field(default_factory=time.time)
    updated_at: float = field(default_factory=time.time)
    template_count: int = 0
    extra: Dict = field(default_factory=dict)

    def to_dict(self) -> dict:
        return {
            "category_id": self.category_id,
            "name": self.name,
            "display_name": self.display_name,
            "parent_id": self.parent_id,
            "depth": self.depth,
            "icon": self.icon,
            "description": self.description,
            "sort_order": self.sort_order,
            "is_system": self.is_system,
            "is_enabled": self.is_enabled,
            "template_count": self.template_count,
        }

    def is_deletable(self) -> bool:
        
        return not self.is_system and self.category_id not in SYSTEM_CATEGORY_IDS

    def can_have_children(self) -> bool:
        
        return self.depth < MAX_CATEGORY_DEPTH - 1

@dataclass
class CategoryTree:
    
    category: TemplateCategory
    children: List["CategoryTree"] = field(default_factory=list)

    def to_dict(self) -> dict:
        result = self.category.to_dict()
        result["children"] = [child.to_dict() for child in self.children]
        return result

    def find_by_id(self, category_id: str) -> Optional["CategoryTree"]:
        
        if self.category.category_id == category_id:
            return self
        for child in self.children:
            found = child.find_by_id(category_id)
            if found:
                return found
        return None

    def flatten(self) -> List[TemplateCategory]:
        
        result = [self.category]
        for child in self.children:
            result.extend(child.flatten())
        return result

def validate_category_name(name: str) -> tuple:
    import re
    if not name or not isinstance(name, str):
        return False, "分类名称不能为空"

    if len(name) > CATEGORY_NAME_MAX_LEN:
        return False, f"分类名称不能超过 {CATEGORY_NAME_MAX_LEN} 个字符"

    if "/" in name or "\\" in name:
        return False, "分类名称不能包含路径分隔符"

    if ".." in name:
        return False, "分类名称不能包含目录穿越序列"

    pattern = re.compile(r'^[a-zA-Z0-9][a-zA-Z0-9_\-]{0,63}$')
    if not pattern.match(name):
        return False, "分类名称只允许字母、数字、下划线和连字符，且必须以字母或数字开头"

    return True, ""
