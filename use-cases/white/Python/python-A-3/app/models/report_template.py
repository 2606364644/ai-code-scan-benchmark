

from dataclasses import dataclass, field
from typing import List, Dict, Any, Optional

ALLOWED_POST_PROCESSORS = {
    "format_currency",
    "calculate_growth",
    "sort_by_value",
    "calculate_percentage",
    "add_rank_column",
}

ALLOWED_OUTPUT_FORMATS = {"json", "csv", "xlsx"}

REPORT_TYPE_SUMMARY = "summary"
REPORT_TYPE_DETAIL = "detail"
REPORT_TYPE_COMPARISON = "comparison"
REPORT_TYPE_TREND = "trend"

ALLOWED_REPORT_TYPES = {
    REPORT_TYPE_SUMMARY,
    REPORT_TYPE_DETAIL,
    REPORT_TYPE_COMPARISON,
    REPORT_TYPE_TREND,
}

@dataclass
class QueryTemplate:
    query_id: str
    dataset: str
    group_by_columns: List[str]
    metric_column: str
    agg_function: str
    date_range_days: int = 30
    filters: Dict[str, Any] = field(default_factory=dict)
    limit: int = 1000

    def to_query_params(self) -> Dict[str, Any]:
        return {
            "dataset": self.dataset,
            "group_by_columns": self.group_by_columns,
            "metrics": [{"column": self.metric_column, "agg": self.agg_function}],
            "filters": self.filters,
            "limit": self.limit,
        }

@dataclass
class ReportTemplate:
    template_id: str
    name: str
    report_type: str
    queries: List[QueryTemplate]
    post_processor: Optional[str]
    output_format: str = "json"
    description: str = ""
    created_by: str = ""
    tags: List[str] = field(default_factory=list)

    def validate(self) -> List[str]:
        
        errors = []
        if self.report_type not in ALLOWED_REPORT_TYPES:
            errors.append(f"report_type {self.report_type!r} 不支持")
        if self.output_format not in ALLOWED_OUTPUT_FORMATS:
            errors.append(f"output_format {self.output_format!r} 不支持")
        if self.post_processor and self.post_processor not in ALLOWED_POST_PROCESSORS:
            errors.append(f"post_processor {self.post_processor!r} 不在白名单中")
        if not self.queries:
            errors.append("模板至少包含一个查询")
        return errors
