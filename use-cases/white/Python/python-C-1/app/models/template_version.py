

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict

VERSION_PATTERN_STR = r'^\d+\.\d+(\.\d+)?$'

MAX_VERSION_HISTORY = 50

CHANGE_TYPE_CREATE = "create"
CHANGE_TYPE_UPDATE = "update"
CHANGE_TYPE_ROLLBACK = "rollback"
CHANGE_TYPE_DELETE = "delete"

ALLOWED_CHANGE_TYPES = {
    CHANGE_TYPE_CREATE,
    CHANGE_TYPE_UPDATE,
    CHANGE_TYPE_ROLLBACK,
    CHANGE_TYPE_DELETE,
}

@dataclass
class TemplateVersion:
    
    version_id: str
    template_id: str
    version_number: str
    file_name: str
    file_hash: str
    file_size: int
    change_type: str
    change_summary: Optional[str] = None
    changed_by: Optional[str] = None
    changed_at: float = field(default_factory=time.time)
    is_current: bool = False
    parent_version_id: Optional[str] = None
    extra: Dict = field(default_factory=dict)

    def to_dict(self) -> dict:
        return {
            "version_id": self.version_id,
            "template_id": self.template_id,
            "version_number": self.version_number,
            "file_name": self.file_name,
            "file_hash": self.file_hash,
            "file_size": self.file_size,
            "change_type": self.change_type,
            "change_summary": self.change_summary,
            "changed_by": self.changed_by,
            "changed_at": self.changed_at,
            "is_current": self.is_current,
        }

@dataclass
class VersionDiff:
    
    from_version_id: str
    to_version_id: str
    from_version_number: str
    to_version_number: str
    file_changed: bool
    size_delta: int
    summary: Optional[str] = None

def parse_version_number(version_str: str) -> Optional[tuple]:
    import re
    if not version_str or not isinstance(version_str, str):
        return None
    pattern = re.compile(VERSION_PATTERN_STR)
    if not pattern.match(version_str):
        return None
    parts = version_str.split(".")
    try:
        major = int(parts[0])
        minor = int(parts[1])
        patch = int(parts[2]) if len(parts) > 2 else 0
        return (major, minor, patch)
    except (ValueError, IndexError):
        return None

def compare_versions(v1: str, v2: str) -> int:
    t1 = parse_version_number(v1)
    t2 = parse_version_number(v2)
    if t1 is None or t2 is None:
        raise ValueError(f"版本号格式非法: {v1!r} 或 {v2!r}")
    if t1 < t2:
        return -1
    if t1 > t2:
        return 1
    return 0

def next_patch_version(current: str) -> str:
    
    parsed = parse_version_number(current)
    if parsed is None:
        raise ValueError(f"版本号格式非法: {current!r}")
    major, minor, patch = parsed
    return f"{major}.{minor}.{patch + 1}"

def build_version_history_summary(versions: List[TemplateVersion]) -> List[dict]:
    
    sorted_versions = sorted(versions, key=lambda v: v.changed_at, reverse=True)
    return [v.to_dict() for v in sorted_versions[:MAX_VERSION_HISTORY]]
