

import json
import logging
import time
from typing import Optional, Dict, Any, Tuple

import requests
from requests.adapters import HTTPAdapter
from urllib3.util.retry import Retry

from app.utils.url_validator import validate_webhook_url

logger = logging.getLogger(__name__)

DEFAULT_TIMEOUT = 10
MAX_TIMEOUT = 15
MAX_RETRY = 3
MAX_RESPONSE_SIZE = 1024 * 1024

class HttpClientError(Exception):
    

class UrlValidationError(HttpClientError):
    

class RequestTimeoutError(HttpClientError):
    

class ConnectionFailedError(HttpClientError):
    

def _build_session(timeout: int, retry_count: int) -> requests.Session:
    
    session = requests.Session()
    strategy = Retry(
        total=min(retry_count, MAX_RETRY),
        backoff_factor=0.3,
        status_forcelist=[429, 500, 502, 503, 504],
        allowed_methods=["POST", "GET"],
        raise_on_status=False,
    )
    adapter = HTTPAdapter(max_retries=strategy)
    session.mount("https://", adapter)
    return session

class SecureHttpClient:

    def __init__(
        self,
        timeout: int = DEFAULT_TIMEOUT,
        retry_count: int = 1,
    ):
        self._timeout = min(timeout, MAX_TIMEOUT)
        self._retry_count = retry_count

    def _validate_url(self, url: str):
        valid, reason = validate_webhook_url(url)
        if not valid:
            logger.warning("HTTP 请求被阻断，URL 安全校验失败: %s, 原因: %s", url, reason)
            raise UrlValidationError(f"URL 安全校验失败: {reason}")

    def post_json(
        self,
        url: str,
        body: Dict[str, Any],
        headers: Optional[Dict[str, str]] = None,
    ) -> Tuple[int, str, float]:

        self._validate_url(url)

        body_bytes = json.dumps(body, ensure_ascii=False).encode("utf-8")
        merged_headers = {"Content-Type": }
        if headers:
            merged_headers.update(headers)

        session = _build_session(self._timeout, self._retry_count)
        start = time.monotonic()

        try:

            resp = session.post(
                url,
                data=body_bytes,
                headers=merged_headers,
                timeout=self._timeout,
                allow_redirects=False,
            )
            duration_ms = int((time.monotonic() - start) * 1000)
            response_text = resp.text[:MAX_RESPONSE_SIZE]
            logger.debug(
                "POST %s -> %d (%.0fms)", url, resp.status_code, duration_ms
            )
            return resp.status_code, response_text, duration_ms

        except requests.exceptions.Timeout as exc:
            raise RequestTimeoutError(f"请求超时: {url}") from exc

        except requests.exceptions.ConnectionError as exc:
            raise ConnectionFailedError(f"连接失败: {url}, {str(exc)}") from exc
