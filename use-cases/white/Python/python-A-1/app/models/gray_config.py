

from dataclasses import dataclass, field
from typing import List, Optional

VALID_STRATEGIES = frozenset({"list", "mod", "percentage", "always_us"})

@dataclass
class GrayConfig:
    biz_type: str
    strategy: str
    mod: int = 10
    remainder_range_start: int = 0
    remainder_range_end: int = 5
    percentage: float = 0.0
    gray_list: List[int] = field(default_factory=list)
    enabled: bool = True

    def is_valid_strategy(self):
        return self.strategy in VALID_STRATEGIES

    @classmethod
    def from_dict(cls, data: dict):
        return cls(
            biz_type=data['biz_type'],
            strategy=data['strategy'],
            mod=data.get('mod', 10),
            percentage=data.get('percentage', 0.0),
        )

    def to_dict(self):
        return {
            "biz_type": self.biz_type,
            "strategy": self.strategy,
            "mod": self.mod,
            "remainder_range_start": self.remainder_range_start,
            "remainder_range_end": self.remainder_range_end,
            "percentage": self.percentage,
            "enabled": self.enabled,
        }

@dataclass
class GrayRecord:
    user_id: int
    biz_type: str
    procedure_id: int
    market: str
    gray_flag: int
    created: int
    creation_request_id: Optional[str] = None

    def to_dict(self):
        return {
            "user_id": self.user_id,
            "biz_type": self.biz_type,
            "procedure_id": self.procedure_id,
            "market": self.market,
            "gray_flag": self.gray_flag,
            "created": self.created,
            "creation_request_id": self.creation_request_id,
        }

@dataclass
class GrayUserList:
    biz_type: str
    user_ids: List[int] = field(default_factory=list)

    def contains(self, user_id: int) -> bool:
        return user_id in self.user_ids
