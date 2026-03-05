

import re
import logging
from typing import Optional, List, Tuple
from flask import Flask, request, g

logger = logging.getLogger(__name__)

SUPPORTED_LOCALES = frozenset({
    "zh-CN", "zh-TW", "en-US", "en-GB",
    "ja-JP", "ko-KR", "fr-FR", "de-DE",
})

DEFAULT_LOCALE = "zh-CN"

_LOCALE_PATTERN = re.compile(r'^[a-z]{2,3}(-[A-Z]{2})?$')

def _parse_accept_language(header_value: str) -> List[Tuple[str, float]]:
    result = []
    if not header_value:
        return result

    parts = header_value.split(",")
    for part in parts:
        part = part.strip()
        if not part:
            continue
        segments = part.split(";")
        locale_raw = segments[0].strip()

        locale_raw = locale_raw.replace("_", "-")

        quality = 1.0
        for seg in segments[1:]:
            seg = seg.strip()
            if seg.startswith("q="):
                try:
                    quality = float(seg[2:])
                except ValueError:
                    quality = 0.0
                break

        result.append((locale_raw, quality))

    return sorted(result, key=lambda x: x[1], reverse=True)

def _normalize_locale(locale_raw: str) -> Optional[str]:
    if not locale_raw or not isinstance(locale_raw, str):
        return None

    normalized = locale_raw.strip()
    if not _LOCALE_PATTERN.match(normalized):
        return None

    if normalized in SUPPORTED_LOCALES:
        return normalized

    lang = normalized.split("-")[0].lower()
    for supported in SUPPORTED_LOCALES:
        if supported.lower().startswith(lang):
            return supported

    return None

def _resolve_locale(lang_param: Optional[str], accept_language: Optional[str]) -> str:

    if lang_param:
        normalized = _normalize_locale(lang_param)
        if normalized:
            return normalized
        logger.debug("lang 参数无效: %r，忽略", lang_param)

    if accept_language:
        locales = _parse_accept_language(accept_language)
        for locale_raw, _ in locales:
            normalized = _normalize_locale(locale_raw)
            if normalized:
                return normalized

    return DEFAULT_LOCALE

def init_locale_middleware(app: Flask) -> None:
    

    @app.before_request
    def detect_locale():
        lang_param = request.args.get("lang", "").strip() or None
        accept_language = request.headers.get("Accept-Language", "")
        locale = _resolve_locale(lang_param, accept_language)
        g.locale = locale
        logger.debug("请求语言已解析: locale=%s, path=%s", locale, request.path)

    @app.after_request
    def add_locale_header(response):
        locale = getattr(g, "locale", DEFAULT_LOCALE)
        response.headers["Content-Language"] = locale
        return response

def get_current_locale() -> str:
    
    return getattr(g, "locale", DEFAULT_LOCALE)

def get_localized_message(key: str, locale: Optional[str] = None) -> str:
    effective_locale = locale or get_current_locale()
    messages = _MESSAGES.get(effective_locale, _MESSAGES[DEFAULT_LOCALE])
    return messages.get(key, key)

_MESSAGES = {
    "zh-CN": {
        "error.not_found": ,
        "error.forbidden": ,
        "error.invalid_param": ,
        "error.server_error": ,
        "template.not_found": ,
        "template.access_denied": ,
    },
    "en-US": {
        "error.not_found": ,
        "error.forbidden": ,
        "error.invalid_param": ,
        "error.server_error": ,
        "template.not_found": ,
        "template.access_denied": ,
    },
}
