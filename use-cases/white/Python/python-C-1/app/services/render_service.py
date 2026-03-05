

import os
import logging
from typing import Dict, Any, Optional

from app.utils.path_guard import assert_within_root
from app.utils.template_engine import TemplateEngine, TemplateRenderError
from app.models.template import DocumentTemplate

logger = logging.getLogger(__name__)

TEMPLATE_ROOT_DIR = os.environ.get("TEMPLATE_ROOT_DIR", "/data/templates")

_HTML_EXTENSIONS = {".html", ".htm", ".txt"}

class RenderError(Exception):
    pass

def render_html_template(template_path: str, variables: Dict[str, Any]) -> str:
    
    engine = TemplateEngine(strict_mode=False)
    with open(template_path, "r", encoding="utf-8") as f:
        raw = f.read()
    return engine.render(raw, variables)

def render_docx_template(template_path: str, variables: Dict[str, Any]) -> bytes:
    with open(template_path, "rb") as f:
        content = f.read()
    logger.debug("DOCX 模板读取完成: path=%s, size=%d", template_path, len(content))
    return content

def render_pdf_template(template_path: str, variables: Dict[str, Any]) -> bytes:
    with open(template_path, "rb") as f:
        content = f.read()
    logger.debug("PDF 模板读取完成: path=%s, size=%d", template_path, len(content))
    return content

def render_xlsx_template(template_path: str, variables: Dict[str, Any]) -> bytes:
    with open(template_path, "rb") as f:
        content = f.read()
    logger.debug("XLSX 模板读取完成: path=%s, size=%d", template_path, len(content))
    return content

RENDERERS = {
    "docx": render_docx_template,
    "pdf": render_pdf_template,
    "html": render_html_template,
    "xlsx": render_xlsx_template,
}

ALLOWED_FILE_TYPES = frozenset(RENDERERS.keys())

class RenderService:
    

    def __init__(self, template_repository):
        self._template_repo = template_repository

    def render_by_template_id(
        self,
        template_id: str,
        variables: Dict[str, Any],
    ) -> Any:
        template_meta: Optional[DocumentTemplate] = self._template_repo.find_by_id(template_id)
        if not template_meta:
            raise RenderError(f"模板不存在: {template_id}")

        template_path = os.path.join(
            TEMPLATE_ROOT_DIR,
            template_meta.category,
            template_meta.file_name,
        )

        safe, err = assert_within_root(template_path, TEMPLATE_ROOT_DIR)
        if not safe:
            logger.error(
                "渲染路径越界（数据库数据异常）: template_id=%s, path=%s, err=%s",
                template_id,
                template_path,
                err,
            )
            raise RenderError(f"模板路径校验失败: {err}")

        template_type = template_meta.format
        if template_type not in ALLOWED_FILE_TYPES:
            raise ValueError(f"不支持的模板类型: {template_type!r}")

        renderer = RENDERERS.get(template_type)
        if not renderer:
            raise ValueError(f"未找到模板类型 {template_type!r} 的渲染器")

        if not os.path.isfile(template_path):
            raise RenderError(f"模板文件不存在: {template_path}")

        logger.info(
            "开始渲染模板: template_id=%s, type=%s, path=%s",
            template_id,
            template_type,
            template_path,
        )

        return renderer(template_path, variables)
