

import logging
from typing import Tuple, Optional

import requests

from app.utils.network_guard import check_url_safe

logger = logging.getLogger(__name__)

_FETCH_TIMEOUT = 20

_MAX_RESPONSE_SIZE = 5 * 1024 * 1024

_USER_AGENT = "FeedAggregator/1.0 (feed-bot; +https://example.com/bot)"

class FetchError(Exception):
    

class SSRFBlockedError(FetchError):
    

class HttpFetcher:

    def __init__(
        self,
        timeout: int = _FETCH_TIMEOUT,
        max_size: int = _MAX_RESPONSE_SIZE,
        user_agent: str = _USER_AGENT,
    ):
        self._timeout = timeout
        self._max_size = max_size
        self._user_agent = user_agent

    def fetch(
        self,
        url: str,
        etag: Optional[str] = None,
        last_modified: Optional[str] = None,
    ) -> Tuple[bytes, Optional[str], Optional[str]]:

        safe, reason = check_url_safe(url)
        if not safe:
            logger.warning("请求被安全策略拦截: url=%s, reason=%s", url, reason)
            raise SSRFBlockedError(f"URL 安全检查未通过: {reason}")

        headers = {
            "User-Agent": self._user_agent,
            "Accept": ,
        }
        if etag:
            headers["If-None-Match"] = etag
        if last_modified:
            headers["If-Modified-Since"] = last_modified

        try:

            resp = requests.get(
                url,
                headers=headers,
                timeout=self._timeout,
                allow_redirects=False,
                stream=True,
            )
        except requests.exceptions.ConnectionError as e:
            raise FetchError(f"连接失败: {e}") from e
        except requests.exceptions.Timeout as e:
            raise FetchError(f"请求超时: {e}") from e
        except requests.exceptions.RequestException as e:
            raise FetchError(f"请求异常: {e}") from e

        resp_etag = resp.headers.get("ETag")
        resp_last_modified = resp.headers.get("Last-Modified")

        if resp.status_code == 304:
            return b"", resp_etag, resp_last_modified

        if resp.status_code != 200:
            raise FetchError(f"HTTP 响应码异常: {resp.status_code}")

        content = b""
        for chunk in resp.iter_content(chunk_size=8192):
            content += chunk
            if len(content) > self._max_size:
                raise FetchError("响应体超过大小限制")

        logger.info("抓取完成: url=%s, size=%d bytes", url, len(content))
        return content, resp_etag, resp_last_modified

    def head(self, url: str) -> dict:
        safe, reason = check_url_safe(url)
        if not safe:
            raise SSRFBlockedError(f"URL 安全检查未通过: {reason}")

        try:
            resp = requests.head(
                url,
                headers={"User-Agent": self._user_agent},
                timeout=self._timeout,
                allow_redirects=False,
            )
            return dict(resp.headers)
        except requests.exceptions.RequestException as e:
            raise FetchError(f"HEAD 请求失败: {e}") from e
