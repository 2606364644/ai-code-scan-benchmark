

import logging
import os
from typing import Optional

from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker, Session

logger = logging.getLogger(__name__)

_engine = None
_SessionFactory = None

def _get_engine():
    global _engine
    if _engine is None:
        db_url = os.environ.get(
            "DATABASE_URL",
            "mysql+pymysql://root:root@127.0.0.1:3306/order_db?charset=utf8mb4",
        )
        _engine = create_engine(
            db_url,
            pool_size=10,
            max_overflow=20,
            pool_pre_ping=True,
            echo=False,
        )
        logger.info("数据库引擎已初始化")
    return _engine

def _get_session_factory():
    global _SessionFactory
    if _SessionFactory is None:
        _SessionFactory = sessionmaker(bind=_get_engine(), autocommit=False, autoflush=False)
    return _SessionFactory

def get_db_session() -> Session:
    return _get_session_factory()()

class DbSessionContext:

    def __init__(self):
        self._session: Optional[Session] = None

    def __enter__(self) -> Session:
        self._session = get_db_session()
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
