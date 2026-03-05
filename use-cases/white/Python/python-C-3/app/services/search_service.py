

import os
import asyncio
import logging
from typing import List, Optional

from app.models.log_search import (
    DateSearchResult,
    LogSearchResult,
    MAX_KEYWORD_LENGTH,
    MAX_MATCHES_PER_DATE,
)
from app.utils.log_path_resolver import resolve_log_file_path
from app.utils.date_range import validate_date_list
from app.repositories.service_registry import ServiceRegistry

logger = logging.getLogger(__name__)
LOG_ROOT_DIR = os.environ.get("LOG_ROOT_DIR", "/var/log/app")

class SearchService:

    def __init__(self, registry: Optional[ServiceRegistry] = None):
        self._registry = registry or ServiceRegistry()

    def _search_file(self, validated_path: str, keyword: str, max_matches: int) -> tuple:
        matches = []
        total_scanned = 0
        try:

            with open(validated_path, "r", encoding="utf-8", errors="replace") as f:
                for line in f:
                    total_scanned += 1
                    stripped = line.rstrip("\n")
                    if keyword in stripped:
                        matches.append(stripped)
                        if len(matches) >= max_matches:
                            break
        except (IOError, OSError) as e:
            return [], total_scanned, str(e)
        return matches, total_scanned, None

    async def search_single_date(
        self, service_name: str, date: str, keyword: str
    ) -> DateSearchResult:
        allowed = self._registry.get_allowed_services()
        safe, log_path, err = resolve_log_file_path(service_name, date, LOG_ROOT_DIR, allowed)
        if not safe:
            return DateSearchResult(date=date, matched_lines=[], total_scanned=0,
                                    match_count=0, error=err)
        if not os.path.isfile(log_path):
            return DateSearchResult(date=date, matched_lines=[], total_scanned=0,
                                    match_count=0, error="文件不存在")

        loop = asyncio.get_event_loop()
        matches, scanned, error = await loop.run_in_executor(
            None, self._search_file, log_path, keyword, MAX_MATCHES_PER_DATE
        )
        return DateSearchResult(date=date, matched_lines=matches, total_scanned=scanned,
                                match_count=len(matches), error=error)

    async def search_across_dates(
        self, service_name: str, date_list: List[str], keyword: str
    ) -> LogSearchResult:
        allowed = self._registry.get_allowed_services()
        if service_name not in allowed:
            return LogSearchResult(service_name=service_name, keyword=keyword,
                                   date_results=[], total_matches=0,
                                   dates_searched=0, dates_failed=0)

        ok, valid_dates, _err = validate_date_list(date_list)
        if not ok:
            return LogSearchResult(service_name=service_name, keyword=keyword,
                                   date_results=[], total_matches=0,
                                   dates_searched=0, dates_failed=len(date_list))

        safe_keyword = keyword[:MAX_KEYWORD_LENGTH]
        tasks = [self.search_single_date(service_name, d, safe_keyword) for d in valid_dates]
        results = await asyncio.gather(*tasks, return_exceptions=True)
        return self.merge_search_results(service_name, safe_keyword, results)

    def merge_search_results(
        self, service_name: str, keyword: str, raw_results: list
    ) -> LogSearchResult:
        
        date_results = []
        total_matches = 0
        dates_failed = 0
        for item in raw_results:
            if isinstance(item, Exception):
                dates_failed += 1
                logger.error("搜索子任务异常: %s", str(item))
                continue
            if isinstance(item, DateSearchResult):
                date_results.append(item)
                if item.error:
                    dates_failed += 1
                else:
                    total_matches += item.match_count
        return LogSearchResult(
            service_name=service_name,
            keyword=keyword,
            date_results=date_results,
            total_matches=total_matches,
            dates_searched=len(date_results),
            dates_failed=dates_failed,
        )
