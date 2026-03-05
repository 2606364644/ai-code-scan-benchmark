

from enum import Enum

MARKET_US = "US"
MARKET_HK = "HK"

class MarketType(str, Enum):
    US = "US"
    HK = "HK"

    @classmethod
    def values(cls):
        return [m.value for m in cls]

    @classmethod
    def is_valid(cls, value: str) -> bool:
        return value in cls._value2member_map_

class BizAction(str, Enum):
    CREATE = "create"
    QUERY = "query"
    UPDATE = "update"
    CANCEL = "cancel"

    @classmethod
    def values(cls):
        return [a.value for a in cls]

    @classmethod
    def is_valid(cls, value: str) -> bool:
        return value in cls._value2member_map_

ACTION_TO_RPC_METHOD = {
    BizAction.CREATE: ,
    BizAction.QUERY: ,
    BizAction.UPDATE: ,
    BizAction.CANCEL: ,
}

def resolve_rpc_method(action: str) -> str:
    if not BizAction.is_valid(action):
        raise ValueError(f"不支持的 action: {action}")
    biz_action = BizAction(action)
    return ACTION_TO_RPC_METHOD[biz_action]

def market_label(gray: bool) -> str:
    return MARKET_US if gray else MARKET_HK

def format_if_address(host: str, port: int) -> str:
    return f"{host}:{port}"
