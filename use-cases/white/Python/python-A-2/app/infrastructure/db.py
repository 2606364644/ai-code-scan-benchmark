

import logging
import os
from typing import Generator

from sqlalchemy import create_engine, event, text
from sqlalchemy.orm import sessionmaker, Session
from sqlalchemy.pool import QueuePool

logger = logging.getLogger(__name__)

_DATABASE_URL = os.environ.get(
    "DATABASE_URL",
    "postgresql://app_user:app_pass@localhost:5432/export_db",
)

_engine = None
_SessionFactory = None

def _get_engine():
    global _engine
    if _engine is None:
        _engine = create_engine(
            _DATABASE_URL,
            poolclass=QueuePool,
            pool_size=10,
            max_overflow=20,
            pool_pre_ping=True,
            pool_recycle=3600,
            echo=False,
        )

        @event.listens_for(_engine, "connect")
        def set_search_path(dbapi_conn, connection_record):
            cursor = dbapi_conn.cursor()
            cursor.execute("SET search_path TO public")
            cursor.close()

        logger.info("数据库引擎已初始化: %s", _DATABASE_URL.split("@")[-1])
    return _engine

def _get_session_factory() -> sessionmaker:
    global _SessionFactory
    if _SessionFactory is None:
        _SessionFactory = sessionmaker(
            bind=_get_engine(),
            autocommit=False,
            autoflush=False,
            expire_on_commit=False,
        )
    return _SessionFactory

def get_db_session() -> Session:
    
    factory = _get_session_factory()
    return factory()

def get_db_session_ctx() -> Generator[Session, None, None]:
    
    session = get_db_session()
    try:
        yield session
        session.commit()
    except Exception:
        session.rollback()
        raise
    finally:
        session.close()

def check_db_health() -> bool:
    
    try:
        session = get_db_session()
        session.execute(text("SELECT 1"))
        session.close()
        return True
    except Exception as e:
        logger.error("数据库健康检查失败: %s", str(e))
        return False

def get_db_version() -> str:
    
    try:
        session = get_db_session()
        result = session.execute(text("SELECT version()")).scalar()
        session.close()
        return result or "unknown"
    except Exception as e:
        logger.error("获取数据库版本失败: %s", str(e))
        return "unknown"
