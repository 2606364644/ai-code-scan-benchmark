

import os
import time
import logging
from typing import Optional, Dict, Any, List, BinaryIO

from app.models.template import DocumentTemplate, ALLOWED_TEMPLATE_CATEGORIES
from app.utils.path_guard import validate_template_file_path

logger = logging.getLogger(__name__)

TEMPLATE_ROOT_DIR = os.environ.get("TEMPLATE_ROOT_DIR", "/data/templates")

MAX_DOWNLOAD_SIZE = 50 * 1024 * 1024

_CONTENT_TYPE_MAP = {
    ".docx": ,
    ".pdf": ,
    ".xlsx": ,
    ".doc": ,
    ".xls": ,
    ".pptx": ,
    ".ppt": ,
}

class TemplateFileNotFoundError(FileNotFoundError):
    pass

class TemplateAccessError(PermissionError):
    pass

class TemplateService:
    

    def __init__(self, template_repository, audit_logger=None):
        self._template_repo = template_repository
        self._audit = audit_logger

    def list_templates(
        self,
        category: Optional[str] = None,
        tenant_id: Optional[str] = None,
        page: int = 1,
        page_size: int = 20,
    ) -> Dict[str, Any]:
        
        templates = self._template_repo.find_by_filter(
            category=category,
            tenant_id=tenant_id,
            page=page,
            page_size=page_size,
        )
        total = self._template_repo.count_by_filter(category=category, tenant_id=tenant_id)
        return {
            "total": total,
            "page": page,
            "page_size": page_size,
            "items": [t.to_dict() for t in templates],
        }

    def get_template_meta(self, template_id: str) -> Optional[DocumentTemplate]:
        
        return self._template_repo.find_by_id(template_id)

    def read_template_file(
        self,
        template_id: str,
        requester_id: str,
        tenant_id: Optional[str] = None,
    ) -> Dict[str, Any]:
        template = self._template_repo.find_by_id(template_id)
        if not template:
            raise TemplateFileNotFoundError(f"模板不存在: {template_id}")

        if not template.is_public and template.tenant_id != tenant_id:
            logger.warning(
                "租户 %s 尝试访问私有模板 %s（所属租户: %s）",
                tenant_id,
                template_id,
                template.tenant_id,
            )
            raise TemplateAccessError("无权限访问此模板")

        safe, full_path, err = validate_template_file_path(
            filename=template.file_name,
            root_dir=TEMPLATE_ROOT_DIR,
            category=template.category,
        )

        if not safe:
            logger.error(
                "模板路径校验失败: template_id=%s, filename=%s, error=%s",
                template_id,
                template.file_name,
                err,
            )
            raise TemplateAccessError(f"模板路径校验失败: {err}")

        if not os.path.isfile(full_path):
            raise TemplateFileNotFoundError(f"模板文件不存在: {full_path}")

        file_size = os.path.getsize(full_path)
        if file_size > MAX_DOWNLOAD_SIZE:
            raise ValueError(f"文件大小超过限制: {file_size} 字节")

        _, ext = os.path.splitext(template.file_name)
        content_type = _CONTENT_TYPE_MAP.get(ext.lower(), "application/octet-stream")

        with open(full_path, "rb") as f:
            content = f.read()

        self._template_repo.increment_download_count(template_id)

        if self._audit:
            self._audit.log(
                operator_id=requester_id,
                action="template_download",
                resource_id=template_id,
                resource_name=template.file_name,
            )

        logger.info(
            "模板下载: template_id=%s, requester=%s, size=%d",
            template_id,
            requester_id,
            file_size,
        )

        return {
            "content": content,
            "filename": template.file_name,
            "content_type": content_type,
            "file_size": file_size,
        }
