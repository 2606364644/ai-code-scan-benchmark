

import time
import logging as log
from flask import request, g

def register_logging_middleware(app):
    @app.before_request
    def log_request_start():
        g.start_time = time.time()
        if request.content_type and 'json' in request.content_type:
            body_preview = _safe_preview(request.get_data(as_text=True), max_len=200)
        else:
            body_preview = '-'
        log.info(
            'REQUEST START method=%s path=%s remote=%s body_preview=%s',
            request.method, request.path,
            request.remote_addr, body_preview,
        )

    @app.after_request
    def log_request_end(response):
        elapsed_ms = int((time.time() - getattr(g, 'start_time', time.time())) * 1000)
        log.info(
            'REQUEST END method=%s path=%s status=%d elapsed_ms=%d',
            request.method, request.path,
            response.status_code, elapsed_ms,
        )
        return response

    @app.teardown_request
    def log_request_exception(exc):
        if exc is not None:
            log.error(
                'REQUEST EXCEPTION method=%s path=%s error=%s',
                request.method, request.path, exc,
            )

def _safe_preview(text: str, max_len: int = 200) -> str:
    if not text:
        return '-'
    preview = text[:max_len]
    if len(text) > max_len:
        preview += '...(truncated)'
    return preview
