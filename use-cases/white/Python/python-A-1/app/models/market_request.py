

from dataclasses import dataclass, field
from typing import Optional

MARKET_US = "US"
MARKET_HK = "HK"
VALID_MARKETS = frozenset({MARKET_US, MARKET_HK})

VALID_ACTIONS = frozenset({"create", "query", "update", "cancel"})

@dataclass
class MarketRequest:
    action: str
    user_id: int
    market: str
    biz_type: str = ""
    procedure_id: Optional[int] = None
    request_id: Optional[str] = None

    def is_valid(self):
        if self.action not in VALID_ACTIONS:
            return False, f"不支持的操作类型: {self.action}"
        if self.market not in VALID_MARKETS:
            return False, f"不支持的市场: {self.market}"
        if self.user_id <= 0:
            return False, "user_id 必须为正整数"
        return True, None

    @classmethod
    def from_dict(cls, data: dict):
        return cls(
            action=data['action'],
            user_id=int(data['user_id']),
            market=data['market'],
            biz_type=data.get('biz_type', ''),
            procedure_id=data.get('procedure_id'),
            request_id=data.get('request_id'),
        )

@dataclass
class MarketResponse:
    success: bool
    market: str = ""
    gray: bool = False
    error_code: str = ""
    error_msg: str = ""
    data: dict = field(default_factory=dict)

    def to_dict(self):
        return {
            "success": self.success,
            "market": self.market,
            "gray": self.gray,
            "error_code": self.error_code,
            "error_msg": self.error_msg,
            "data": self.data,
        }

@dataclass
class RouteDecision:
    target_market: str
    gray: bool
    if_address: tuple
    rpc_method_name: str

    def is_us_market(self):
        return self.target_market == MARKET_US
