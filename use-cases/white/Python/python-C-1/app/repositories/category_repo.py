

import time
import logging
from typing import Optional, List, Dict

from app.models.template_category import (
    TemplateCategory,
    CategoryTree,
    SYSTEM_CATEGORY_IDS,
    validate_category_name,
)

logger = logging.getLogger(__name__)

class CategoryRepository:
    

    def __init__(self):
        self._store: Dict[str, TemplateCategory] = {}
        self._init_fixtures()

    def _init_fixtures(self):
        
        system_categories = [
            TemplateCategory(
                category_id="contract",
                name="contract",
                display_name="合同类",
                depth=0,
                icon="file-contract",
                description="各类合同协议模板",
                sort_order=1,
                is_system=True,
                is_enabled=True,
            ),
            TemplateCategory(
                category_id="invoice",
                name="invoice",
                display_name="发票类",
                depth=0,
                icon="file-invoice",
                description="财务发票申请模板",
                sort_order=2,
                is_system=True,
                is_enabled=True,
            ),
            TemplateCategory(
                category_id="report",
                name="report",
                display_name="报告类",
                depth=0,
                icon="file-chart",
                description="各类分析报告模板",
                sort_order=3,
                is_system=True,
                is_enabled=True,
            ),
            TemplateCategory(
                category_id="letter",
                name="letter",
                display_name="函件类",
                depth=0,
                icon="envelope",
                description="商务函件模板",
                sort_order=4,
                is_system=True,
                is_enabled=True,
            ),
            TemplateCategory(
                category_id="hr",
                name="hr",
                display_name="人力资源类",
                depth=0,
                icon="users",
                description="HR 相关文件模板",
                sort_order=5,
                is_system=True,
                is_enabled=True,
            ),
        ]
        for cat in system_categories:
            self._store[cat.category_id] = cat

    def find_by_id(self, category_id: str) -> Optional[TemplateCategory]:
        
        return self._store.get(category_id)

    def find_all(self, tenant_id: Optional[str] = None) -> List[TemplateCategory]:
        
        result = []
        for cat in self._store.values():
            if not cat.is_enabled:
                continue

            if cat.tenant_id is None or cat.tenant_id == tenant_id:
                result.append(cat)
        return sorted(result, key=lambda c: (c.depth, c.sort_order))

    def find_root_categories(self, tenant_id: Optional[str] = None) -> List[TemplateCategory]:
        
        return [c for c in self.find_all(tenant_id) if c.parent_id is None]

    def find_children(self, parent_id: str) -> List[TemplateCategory]:
        
        return [
            c for c in self._store.values()
            if c.parent_id == parent_id and c.is_enabled
        ]

    def build_tree(self, tenant_id: Optional[str] = None) -> List[CategoryTree]:
        
        roots = self.find_root_categories(tenant_id)
        return [self._build_subtree(root) for root in roots]

    def _build_subtree(self, cat: TemplateCategory) -> CategoryTree:
        children = self.find_children(cat.category_id)
        child_trees = [self._build_subtree(c) for c in children]
        return CategoryTree(category=cat, children=child_trees)

    def save(self, category: TemplateCategory) -> TemplateCategory:
        

        valid, err = validate_category_name(category.name)
        if not valid:
            raise ValueError(f"分类名称非法: {err}")

        existing = self._store.get(category.category_id)
        if existing and existing.is_system and existing.name != category.name:
            raise ValueError("系统内置分类的名称不可修改")

        category.updated_at = time.time()
        self._store[category.category_id] = category
        logger.info("分类已保存: category_id=%s, name=%s", category.category_id, category.name)
        return category

    def delete(self, category_id: str) -> bool:
        
        cat = self._store.get(category_id)
        if not cat:
            return False
        if not cat.is_deletable():
            raise ValueError(f"系统内置分类不可删除: {category_id}")

        children = self.find_children(category_id)
        if children:
            raise ValueError(f"分类下存在子分类，无法删除: {category_id}")
        del self._store[category_id]
        logger.info("分类已删除: category_id=%s", category_id)
        return True

    def update_template_count(self, category_id: str, delta: int) -> None:
        
        cat = self._store.get(category_id)
        if cat:
            cat.template_count = max(0, cat.template_count + delta)
