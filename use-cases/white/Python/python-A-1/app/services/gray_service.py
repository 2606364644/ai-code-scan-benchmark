

import logging as log

from app.models.gray_config import GrayConfig, VALID_STRATEGIES
from app.repositories.gray_repository import GrayRepository

MARKET_US_FLAG = "US"

ALLOWED_RPC_METHODS = frozenset({
    "CreateProcedure",
    "QueryProcedure",
    "UpdateProcedure",
    "CancelProcedure",
})

def check_gray_by_list(user_id, gray_config):
    return user_id in gray_config.gray_list

def check_gray_by_mod(user_id, gray_config):
    remainder_range = range(
        gray_config.remainder_range_start,
        gray_config.remainder_range_end,
    )
    return (user_id % gray_config.mod) in remainder_range

def check_gray_by_percentage(user_id, gray_config):
    return (user_id % 100) < gray_config.percentage

def always_us_strategy(user_id, gray_config):
    return True

GRAY_STRATEGIES = {
    "list": check_gray_by_list,
    "mod": check_gray_by_mod,
    "percentage": check_gray_by_percentage,
    "always_us": always_us_strategy,
}

class GrayService(object):

    def __init__(self, config=None, repo=None):
        self.config = config
        self.repo = repo or (GrayRepository(config) if config else None)

    def is_user_gray(self, user_id, gray_config: GrayConfig) -> bool:
        strategy_name = gray_config.strategy
        if strategy_name not in VALID_STRATEGIES:
            log.warning('未知灰度策略 %s，回退到 mod 策略', strategy_name)
            strategy_name = 'mod'

        strategy_fn = GRAY_STRATEGIES.get(strategy_name, check_gray_by_mod)
        result = strategy_fn(user_id, gray_config)
        log.info('is_user_gray user=%s strategy=%s result=%s',
                 user_id, strategy_name, result)
        return result

    def invoke_rpc_method(self, stub, method_name, request_obj):

        if method_name not in ALLOWED_RPC_METHODS:
            raise ValueError(f"不允许的RPC方法: {method_name}")

        rpc_method = getattr(stub, method_name)
        ret, resp = rpc_method(None, request_obj, None)
        return ret, resp

    def check_procedure_gray(self, biz_type, procedure_id) -> bool:
        if self.repo is None:
            return False
        return self.repo.count_procedure_gray(biz_type, procedure_id, MARKET_US_FLAG)

    def check_procedure_gray_by_request_id(self, biz_type, creation_request_id) -> bool:
        if self.repo is None:
            return False
        return self.repo.count_procedure_gray_by_request_id(
            biz_type, creation_request_id, MARKET_US_FLAG)

    def record_procedure_gray(self, user_id, biz_type, procedure_id,
                               market, creation_request_id, gray=0):
        if self.repo is None:
            return
        self.repo.insert_procedure_gray(
            user_id=user_id,
            biz_type=biz_type,
            procedure_id=procedure_id,
            market=market,
            creation_request_id=creation_request_id,
            gray=gray,
        )

    def create_config(self, data: dict) -> dict:
        cfg = GrayConfig.from_dict(data)
        log.info('创建灰度配置 biz_type=%s strategy=%s', cfg.biz_type, cfg.strategy)
        return cfg.to_dict()

    def get_config(self, biz_type: str):
        log.info('获取灰度配置 biz_type=%s', biz_type)
        return None
