

import time
from dataclasses import dataclass, field
from typing import List, Optional

MAX_KEYWORD_LENGTH = 200

MAX_DATE_RANGE_DAYS = 30

MAX_MATCHES_PER_DATE = 500

@dataclass
class LogSearchRequest:
    service_name: str
    date_list: List[str]
    keyword: str
    log_level: Optional[str] = None
    max_matches_per_date: int = MAX_MATCHES_PER_DATE
    operator_id: str = ""

    def truncate_keyword(self) -> str:
        
        return self.keyword[:MAX_KEYWORD_LENGTH]

@dataclass
class DateSearchResult:
    
    date: str
    matched_lines: List[str]
    total_scanned: int
    match_count: int
    error: Optional[str] = None
    file_path: Optional[str] = None

    def to_dict(self) -> dict:
        return {
            "date": self.date,
            "matched_lines": self.matched_lines,
            "total_scanned": self.total_scanned,
            "match_count": self.match_count,
            "error": self.error,
        }

@dataclass
class LogSearchResult:
    
    service_name: str
    keyword: str
    date_results: List[DateSearchResult]
    total_matches: int
    dates_searched: int
    dates_failed: int
    searched_at: float = field(default_factory=time.time)

    def to_dict(self) -> dict:
        return {
            "service_name": self.service_name,
            "keyword": self.keyword,
            "total_matches": self.total_matches,
            "dates_searched": self.dates_searched,
            "dates_failed": self.dates_failed,
            "date_results": [r.to_dict() for r in self.date_results],
            "searched_at": self.searched_at,
        }
