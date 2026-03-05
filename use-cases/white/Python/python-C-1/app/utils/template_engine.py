

import re
import logging
from typing import Any, Dict, Optional

import app.utils.template_filters as filters_module

logger = logging.getLogger(__name__)

_VAR_PATTERN = re.compile(
    r'\{\{\s*([a-zA-Z_][a-zA-Z0-9_.]*)\s*(?:\|\s*([a-zA-Z_][a-zA-Z0-9_]*))?\s*\}\}'
)

MAX_RENDER_DEPTH = 5

MAX_SUBSTITUTIONS = 1000

class TemplateRenderError(Exception):
    
    pass

class TemplateEngine:
    

    def __init__(self, strict_mode: bool = False):
        self._strict_mode = strict_mode

    def render(self, template_text: str, variables: Dict[str, Any], depth: int = 0) -> str:
        if depth > MAX_RENDER_DEPTH:
            raise TemplateRenderError(f"模板渲染递归深度超过上限 {MAX_RENDER_DEPTH}")

        substitution_count = 0
        result = template_text

        def replace_var(match: re.Match) -> str:
            nonlocal substitution_count
            substitution_count += 1
            if substitution_count > MAX_SUBSTITUTIONS:
                raise TemplateRenderError(f"模板变量替换次数超过上限 {MAX_SUBSTITUTIONS}")

            var_name = match.group(1)
            filter_name = match.group(2)

            value = self._resolve_variable(var_name, variables)

            if value is None:
                if self._strict_mode:
                    raise TemplateRenderError(f"未定义的模板变量: {var_name!r}")
                return match.group(0)

            str_value = str(value)

            if filter_name:
                str_value = self._apply_filter(str_value, filter_name)

            return str_value

        result = _VAR_PATTERN.sub(replace_var, result)
        return result

    def _resolve_variable(self, var_name: str, variables: Dict[str, Any]) -> Optional[Any]:
        
        parts = var_name.split(".")
        current = variables
        for part in parts:
            if isinstance(current, dict):
                current = current.get(part)
            elif hasattr(current, part):
                current = getattr(current, part)
            else:
                return None
            if current is None:
                return None
        return current

    def _apply_filter(self, value: str, filter_name: str) -> str:

        filter_fn = getattr(filters_module, f"filter_{filter_name}", None)
        if filter_fn is None:
            logger.debug("未知过滤器 %r，跳过处理", filter_name)
            return value
        if not callable(filter_fn):
            logger.warning("template_filters.filter_%s 不是可调用对象，跳过", filter_name)
            return value
        try:
            return filter_fn(value)
        except Exception as exc:
            logger.warning("过滤器 filter_%s 执行异常: %s", filter_name, exc)
            return value

    def extract_variables(self, template_text: str) -> list:
        
        matches = _VAR_PATTERN.findall(template_text)
        seen = set()
        result = []
        for var_name, _ in matches:
            if var_name not in seen:
                seen.add(var_name)
                result.append(var_name)
        return result

    def validate_variables(self, template_text: str, variables: Dict[str, Any]) -> list:
        
        required = self.extract_variables(template_text)
        missing = []
        for var_name in required:
            if self._resolve_variable(var_name, variables) is None:
                missing.append(var_name)
        return missing
