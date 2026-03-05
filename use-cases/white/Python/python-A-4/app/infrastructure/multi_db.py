

import logging
import os
from typing import Dict, Optional

from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker, Session

from app.utils.year_validator import validate_year, YearValidationError

logger = logging.getLogger(__name__)

_DB_SHARD_ENV_MAP: Dict[str, str] = {
    "shard_0": ,
    "shard_1": ,
    "shard_2": ,
}

_DEFAULT_DB_URL = "mysql+pymysql://root:root@127.0.0.1:3306/order_db?charset=utf8mb4"

_engines: Dict[str, object] = {}
_session_factories: Dict[str, sessionmaker] = {}

def _resolve_shard_key(year_int: int) -> str:
    
    if year_int <= 2021:
        return "shard_0"
    elif year_int <= 2025:
        return "shard_1"
    else:
        return "shard_2"

def _get_engine_for_shard(shard_key: str):
    if shard_key not in _engines:
        env_var = _DB_SHARD_ENV_MAP.get(shard_key, "DATABASE_URL")
        db_url = os.environ.get(env_var, _DEFAULT_DB_URL)
        _engines[shard_key] = create_engine(
            db_url,
            pool_size=5,
            max_overflow=10,
            pool_pre_ping=True,
            echo=False,
        )
        logger.info("分库引擎已初始化: shard=%s", shard_key)
    return _engines[shard_key]

def _get_session_factory_for_shard(shard_key: str) -> sessionmaker:
    if shard_key not in _session_factories:
        engine = _get_engine_for_shard(shard_key)
        _session_factories[shard_key] = sessionmaker(
            bind=engine, autocommit=False, autoflush=False
        )
    return _session_factories[shard_key]

def get_session_for_year(year) -> Session:
    try:
        year_int = validate_year(year)
    except YearValidationError:
        raise

    shard_key = _resolve_shard_key(year_int)
    return _get_session_factory_for_shard(shard_key)()

class MultiDbSessionContext:
    

    def __init__(self, year):
        self._year = year
        self._session: Optional[Session] = None

    def __enter__(self) -> Session:
        self._session = get_session_for_year(self._year)
        return self._session

    def __exit__(self, exc_type, exc_val, exc_tb):
        if self._session is None:
            return
        try:
            if exc_type is None:
                self._session.commit()
            else:
                self._session.rollback()
        finally:
            self._session.close()
