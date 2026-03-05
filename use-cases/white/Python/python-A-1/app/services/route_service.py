

import logging as log

from app.models.market_request import MarketRequest, MarketResponse, VALID_ACTIONS
from app.models.gray_config import GrayConfig
from app.services.gray_service import GrayService

def handle_create_procedure(request_data: dict, gray_config: GrayConfig,
                             gray_service: GrayService) -> dict:
    user_id = request_data['user_id']
    gray = gray_service.is_user_gray(user_id, gray_config)
    market = request_data.get('market', 'HK')

    target = 'US' if (gray or market == 'US') else 'HK'
    log.info('create_procedure user=%s gray=%s target=%s', user_id, gray, target)
    return MarketResponse(success=True, market=target, gray=gray).to_dict()

def handle_query_procedure(request_data: dict, gray_config: GrayConfig,
                            gray_service: GrayService) -> dict:
    biz_type = request_data.get('biz_type', '')
    procedure_id = request_data.get('procedure_id')
    request_id = request_data.get('request_id')

    if procedure_id:
        gray = gray_service.check_procedure_gray(biz_type, procedure_id)
    elif request_id:
        gray = gray_service.check_procedure_gray_by_request_id(biz_type, request_id)
    else:
        return MarketResponse(success=False, error_code='PARAM_INVALID',
                              error_msg='query 需要 procedure_id 或 request_id').to_dict()

    target = 'US' if gray else 'HK'
    log.info('query_procedure biz=%s proc=%s gray=%s target=%s',
             biz_type, procedure_id, gray, target)
    return MarketResponse(success=True, market=target, gray=gray).to_dict()

def handle_update_procedure(request_data: dict, gray_config: GrayConfig,
                             gray_service: GrayService) -> dict:
    biz_type = request_data.get('biz_type', '')
    procedure_id = request_data.get('procedure_id')

    if not procedure_id:
        return MarketResponse(success=False, error_code='PARAM_INVALID',
                              error_msg='update 需要 procedure_id').to_dict()

    gray = gray_service.check_procedure_gray(biz_type, procedure_id)
    target = 'US' if gray else 'HK'
    log.info('update_procedure biz=%s proc=%s gray=%s target=%s',
             biz_type, procedure_id, gray, target)
    return MarketResponse(success=True, market=target, gray=gray).to_dict()

def handle_cancel_procedure(request_data: dict, gray_config: GrayConfig,
                             gray_service: GrayService) -> dict:
    biz_type = request_data.get('biz_type', '')
    procedure_id = request_data.get('procedure_id')

    if not procedure_id:
        return MarketResponse(success=False, error_code='PARAM_INVALID',
                              error_msg='cancel 需要 procedure_id').to_dict()

    gray = gray_service.check_procedure_gray(biz_type, procedure_id)
    target = 'US' if gray else 'HK'
    log.info('cancel_procedure biz=%s proc=%s gray=%s target=%s',
             biz_type, procedure_id, gray, target)
    return MarketResponse(success=True, market=target, gray=gray).to_dict()

MARKET_ROUTE_HANDLERS = {
    "create": handle_create_procedure,
    "query": handle_query_procedure,
    "update": handle_update_procedure,
    "cancel": handle_cancel_procedure,
}

assert set(MARKET_ROUTE_HANDLERS.keys()) == VALID_ACTIONS, \
    "MARKET_ROUTE_HANDLERS 与 VALID_ACTIONS 不一致"

class RouteService(object):

    def __init__(self, gray_service=None):
        self.gray_service = gray_service or GrayService()

        self._default_gray_config = GrayConfig(biz_type='default', strategy='mod')

    def dispatch(self, request_data: dict) -> dict:

        biz_action = request_data.get('action')
        handler = MARKET_ROUTE_HANDLERS.get(biz_action)

        if not handler:
            log.warning('dispatch 拒绝不支持的 action: %s', biz_action)
            raise ValueError("不支持的业务操作")

        gray_config = self._load_gray_config(request_data.get('biz_type', ''))
        log.info('dispatch action=%s biz_type=%s', biz_action, gray_config.biz_type)

        return handler(request_data, gray_config, self.gray_service)

    def _load_gray_config(self, biz_type: str) -> GrayConfig:
        return GrayConfig(biz_type=biz_type or 'default', strategy='mod')
