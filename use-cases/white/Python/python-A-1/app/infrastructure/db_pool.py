

import logging as log

try:
    import pymysql
    from pymysql import cursors as pymysql_cursors
    _PYMYSQL_AVAILABLE = True
except ImportError:
    _PYMYSQL_AVAILABLE = False
    log.warning('pymysql 未安装，数据库功能不可用')

_pool_registry = {}

class _SimplePool(object):
    

    def __init__(self, host, port, user, password, database):
        self.host = host
        self.port = port
        self.user = user
        self.password = password
        self.database = database

    def get(self):
        if not _PYMYSQL_AVAILABLE:
            raise RuntimeError('pymysql 未安装，无法创建数据库连接')
        conn = pymysql.connect(
            host=self.host,
            port=self.port,
            user=self.user,
            password=self.password,
            database=self.database,
            charset='utf8mb4',
            cursorclass=pymysql_cursors.DictCursor,
            autocommit=False,
        )
        log.debug('db_pool: 新建连接 host=%s db=%s', self.host, self.database)
        return conn

def get_db_pool(config):
    host = config.get('mysql_proxy', 'host')
    port = config.getint('mysql_proxy', 'port')
    user = config.get('mysql_proxy', 'user')
    password = config.get('mysql_proxy', 'pswd')
    database = config.get('mysql_proxy', 'dbname')

    cache_key = f"{host}:{port}/{database}"
    if cache_key not in _pool_registry:
        _pool_registry[cache_key] = _SimplePool(
            host=host,
            port=port,
            user=user,
            password=password,
            database=database,
        )
        log.info('db_pool: 初始化连接池 %s', cache_key)

    return _pool_registry[cache_key]

def clear_pool_registry():
    
    _pool_registry.clear()
