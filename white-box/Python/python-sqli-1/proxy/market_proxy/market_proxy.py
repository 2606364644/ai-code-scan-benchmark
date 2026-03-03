# -*- coding: utf-8 -*-

"""
Created on 2018-11-06

@author: rockyxu
@brief: esop系统以后计划部署美股和港股两套，但是对于web是透明的，这个模块用于提供请求路由功能，
        根据流程所属的市场，分别调请求不同的系统。因美股esop系统同时支持美股和港股，之后可能会
        合并到一套系统里，故本proxy支持港股灰度到美股系统,方便之后系统升级。
"""


import six
import time
import functools
import traceback
import logging as log

import cmlb
import monitor

from sba.utils import context as cxt
from sba.utils.simpleorm import SimpleORM
from pyrpc import srpc_channel
from sba.procdata import MarketField


"""
config file

[mysql_proxy]
host = 172.28.249.30
port = 13357
user = fsireplace
pswd = fsi@asd
dbname = fsi_sba_esop
table = proxy_market

[gray_enable]
gray_list = on
gray_mod = on

[gray_list]
list_file = ./gray_user_list.txt

[gray_mod]
mod = 10
# python style range
remainder_range = 0,5

[us_interface]
cmlb_id = 5778
cmlb_flag = 1

[hk_interface]
cmlb_id = 5802
cmlb_flag = 1

"""

PROXY_INTERFACE_EXCEPTION = 900001  # 请求接口发生异常
PROXY_REQ_PARAM_INVALID = 900002    # 请求参数不合法

class GrayMgr(object):
    MON_CREATE_PROXY_TO_HK_MARKET = 0
    MON_CREATE_PROXY_TO_US_MARKET = 0
    MON_CREATE_PROXY_FAIL = 0

    MON_WRITE_PROXY_TO_HK_MARKET = 0
    MON_WRITE_PROXY_TO_US_MARKET = 0
    MON_WRITE_PROXY_FAIL = 0

    MON_QUERY_PROXY_TO_HK_MARKET = 0
    MON_QUERY_PROXY_TO_US_MARKET = 0
    MON_QUERY_PROXY_FAIL = 0

    MON_DEFAULT_PROXY_TO_HK_MARKET = 0
    MON_DEFAULT_PROXY_TO_US_MARKET = 0
    MON_DEFAULT_PROXY_FAIL = 0

    MON_BAD_QUERY_METHOD = 0

    def __init__(self, stub_cls):
        cfg = cxt.config

        self.stub_cls = stub_cls

        self.table = cfg.get('mysql_proxy', 'table')
        self.list_enable = (cfg.has_option('gray_enable', 'gray_list') and
                            cfg.get('gray_enable', 'gray_list') == 'on')
        self.mod_enable = (cfg.has_option('gray_enable', 'gray_mod') and
                           cfg.get('gray_enable', 'gray_mod') == 'on')

        if self.list_enable:
            list_file = cfg.get('gray_list', 'list_file')

            with open(list_file, 'r') as f:
                self.gray_list = [int(r) for r in f]

        if self.mod_enable:
            self.mod = cfg.getint('gray_mod', 'mod')
            self.remainder_range = range(
                *(int(n) for n in cfg.get('gray_mod', 'remainder_range').split(',')))

    def get_req_nn_uid(self, req):
        return req.nn_uid

    def get_req_proc_id(self, req):
        return req.gf.procedure_id

    def get_req_req_id(self, req):
        return req.gf.request_id

    def get_req_market(self, req):
        return req.market

    def get_rsp_proc_id(self, rsp):
        return rsp.ref_gf.procedure_id

    def check_user_gray(self, user_id):
        if self.list_enable and user_id in self.gray_list:
            return True
        if self.mod_enable and (user_id % self.mod in self.remainder_range):
            return True

        return False

    def set_procedure_gray(self, user_id, biz_type, procedure_id, market, creation_request_id, gray=0):
        conn = cxt.pool_mysql_proxy.get()
        cursor = conn.cursor()
        stmt = '''
            INSERT INTO {0} (
                user_id, biz_type, procedure_id, market, gray_flag, created, creation_request_id
            ) VALUES (%s, %s, %s, %s, %s, %s, %s)
            ON DUPLICATE KEY UPDATE
                gray_flag = 1;
        '''.format(self.table)

        try:
            cursor.execute(stmt, (
                user_id, biz_type, procedure_id, market, gray, int(time.time()), creation_request_id))
            conn.commit()
        finally:
            conn.close()

    def get_procedure_gray(self, biz_type, procedure_id):
        conn = cxt.pool_mysql_proxy.get()
        stmt = '''
            SELECT COUNT(*) AS cnt FROM {0}
            WHERE biz_type = %s AND procedure_id = %s AND (market = %s OR gray_flag > 0);
        '''.format(self.table)
        try:
            return six.next(
                SimpleORM(conn, stmt, (biz_type, procedure_id, MarketField.MARKET_US)).get_object()
            ).cnt > 0
        finally:
            conn.close()

    def get_procedure_gray_by_creation_req_id(self, biz_type, creation_request_id):
        conn = cxt.pool_mysql_proxy.get()
        stmt = '''
            SELECT COUNT(*) AS cnt FROM {0}
            WHERE biz_type = %s AND creation_request_id = %s AND (market = %s OR gray_flag > 0);
        '''.format(self.table)

        try:
            return six.next(
                SimpleORM(conn, stmt, (biz_type, creation_request_id, MarketField.MARKET_US)).get_object()
            ).cnt > 0
        finally:
            conn.close()

    def get_if_address(self, gray):
        section = 'us_interface' if gray else 'hk_interface'

        cmlb_id = cxt.config.getint(section, 'cmlb_id')
        cmlb_flag = cxt.config.getint(section, 'cmlb_flag')

        return cmlb.get_address(cmlb_id, cmlb_flag)

    def create_proc_deco(self, biz_type):
        def decorator(func):
            @functools.wraps(func)
            def wrapper(*args, **kw):
                msg, req = args[1:3]
                try:
                    uid = self.get_req_nn_uid(req)
                    request_id = self.get_req_req_id(req)

                    gray = self.check_user_gray(uid)
                    if gray or req.market == MarketField.MARKET_US:
                        if_addr = self.get_if_address(True)
                        monitor.inc(self.MON_CREATE_PROXY_TO_US_MARKET, 1)
                    else:
                        if_addr = self.get_if_address(False)
                        monitor.inc(self.MON_CREATE_PROXY_TO_HK_MARKET, 1)

                    log.info('proxy method: %s, gray: %s', func.__name__, gray)
                    log.info('proxy request to %s:%d' % if_addr)
                    log.info('req: %s', req)

                    ch = srpc_channel.Channel('%s:%d' % if_addr)
                    stub = self.stub_cls(ch)
                    if_ret, if_resp = getattr(stub, func.__name__)(None, req, None)

                    log.info('ret: %d, response: %s', if_ret, if_resp)

                    if if_ret == 0:
                        msg.response.CopyFrom(if_resp)
                    else:
                        msg.response = None

                    msg._head.result = if_ret

                    if if_ret == 0 and if_resp.error_code == 'ok' and (
                            req.market == MarketField.MARKET_US or gray):
                        proc_id = self.get_rsp_proc_id(if_resp)
                        self.set_procedure_gray(
                            user_id=uid, biz_type=biz_type,
                            procedure_id=proc_id,
                            creation_request_id=request_id,
                            market=req.market,
                            gray=gray
                        )

                except Exception as e:
                    monitor.inc(self.MON_CREATE_PROXY_FAIL, 1)
                    log.error('proxy error: %s - %s',
                              e.__class__.__name__, str(e))
                    log.error(traceback.format_exc())
                    msg.response = None
                    msg._head.result = PROXY_INTERFACE_EXCEPTION

                return func(*args, **kw)
            return wrapper
        return decorator

    def query_proc_deco(self, biz_type):
        def decorator(func):
            @functools.wraps(func)
            def wrapper(*args, **kw):
                msg, req = args[1:3]

                method = req.method

                if method not in ('procedure_id', 'request_id'):
                    msg.response = None
                    msg._head.result = PROXY_REQ_PARAM_INVALID
                    monitor.inc(self.MON_BAD_QUERY_METHOD, 1)
                    return func(*args, **kw)

                try:
                    if method == 'procedure_id':
                        proc_id = req.procedure_id
                        gray = self.get_procedure_gray(biz_type, proc_id)
                    else:
                        request_id = req.request_id
                        gray = self.get_procedure_gray_by_creation_req_id(
                            biz_type, request_id)

                    if_addr = self.get_if_address(gray)
                    monitor.inc(self.MON_QUERY_PROXY_TO_US_MARKET if gray else
                                self.MON_QUERY_PROXY_TO_HK_MARKET, 1)

                    log.info('proxy method: %s, gray: %s', func.__name__, gray)
                    log.info('proxy request to %s:%d' % if_addr)
                    log.info('req: %s', req)

                    ch = srpc_channel.Channel('%s:%d' % if_addr)
                    stub = self.stub_cls(ch)
                    rpc_method = getattr(stub, func.__name__)

                    if_ret, if_resp = rpc_method(None, req, None)

                    log.info('ret: %d, response: %s', if_ret, if_resp)

                    if if_ret == 0:
                        msg.response.CopyFrom(if_resp)
                    else:
                        msg.response = None

                    msg._head.result = if_ret

                except Exception as e:
                    monitor.inc(self.MON_QUERY_PROXY_FAIL, 1)
                    log.error('proxy error: %s - %s',
                              e.__class__.__name__, str(e))
                    log.error(traceback.format_exc())
                    msg.response = None
                    msg._head.result = PROXY_INTERFACE_EXCEPTION

                return func(*args, **kw)
            return wrapper
        return decorator

    def write_proc_deco(self, biz_type):
        def decorator(func):
            @functools.wraps(func)
            def wrapper(*args, **kw):
                msg, req = args[1:3]
                try:
                    proc_id = self.get_req_proc_id(req)

                    gray = self.get_procedure_gray(biz_type, proc_id)
                    if_addr = self.get_if_address(gray)
                    monitor.inc(self.MON_WRITE_PROXY_TO_US_MARKET if gray else
                                self.MON_WRITE_PROXY_TO_HK_MARKET, 1)

                    log.info('proxy method: %s, gray: %s', func.__name__, gray)
                    log.info('proxy request to %s:%d' % if_addr)
                    log.info('req: %s', req)

                    ch = srpc_channel.Channel('%s:%d' % if_addr)
                    stub = self.stub_cls(ch)
                    rpc_method = getattr(stub, func.__name__)

                    if_ret, if_resp = rpc_method(None, req, None)

                    log.info('ret: %d, response: %s', if_ret, if_resp)

                    if if_ret == 0:
                        msg.response.CopyFrom(if_resp)
                    else:
                        msg.response = None

                    msg._head.result = if_ret

                except Exception as e:
                    monitor.inc(self.MON_WRITE_PROXY_FAIL, 1)
                    log.error('proxy error: %s - %s',
                              e.__class__.__name__, str(e))
                    log.error(traceback.format_exc())
                    msg.response = None
                    msg._head.result = PROXY_INTERFACE_EXCEPTION

                return func(*args, **kw)
            return wrapper
        return decorator

    def default_deco(self, func):
        @functools.wraps(func)
        def wrapper(*args, **kw):
            msg, req = args[1:3]
            try:
                # use formal interface default
                if_addr = self.get_if_address(False)

                monitor.inc(self.MON_DEFAULT_PROXY_TO_HK_MARKET, 1)

                log.info('default proxy method: %s', func.__name__)
                log.info('req: %s', req)

                ch = srpc_channel.Channel('%s:%d' % if_addr)
                stub = self.stub_cls(ch)
                rpc_method = getattr(stub, func.__name__)

                if_ret, if_resp = rpc_method(None, req, None)

                log.info('ret: %d, response: %s', if_ret, if_resp)

                if if_ret == 0:
                    msg.response.CopyFrom(if_resp)
                else:
                    msg.response = None

                msg._head.result = if_ret
            except Exception as e:
                monitor.inc(self.MON_DEFAULT_PROXY_FAIL, 1)
                log.error('proxy error: %s - %s',
                          e.__class__.__name__, str(e))
                log.error(traceback.format_exc())
                msg.response = None
                msg._head.result = PROXY_INTERFACE_EXCEPTION

            return func(*args, **kw)
        return wrapper

    def us_default_deco(self, func):
        @functools.wraps(func)
        def wrapper(*args, **kw):
            msg, req = args[1:3]
            try:
                # use formal interface default
                if_addr = self.get_if_address(True)

                monitor.inc(self.MON_DEFAULT_PROXY_TO_US_MARKET, 1)

                log.info('us default proxy method: %s', func.__name__)
                log.info('req: %s', req)

                ch = srpc_channel.Channel('%s:%d' % if_addr)
                stub = self.stub_cls(ch)
                rpc_method = getattr(stub, func.__name__)

                if_ret, if_resp = rpc_method(None, req, None)

                log.info('ret: %d, response: %s', if_ret, if_resp)

                if if_ret == 0:
                    msg.response.CopyFrom(if_resp)
                else:
                    msg.response = None

                msg._head.result = if_ret
            except Exception as e:
                monitor.inc(self.MON_DEFAULT_PROXY_FAIL, 1)
                log.error('proxy error: %s - %s',
                          e.__class__.__name__, str(e))
                log.error(traceback.format_exc())
                msg.response = None
                msg._head.result = PROXY_INTERFACE_EXCEPTION

            return func(*args, **kw)
        return wrapper
