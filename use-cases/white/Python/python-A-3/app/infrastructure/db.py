

import os
import logging
from typing import Generator

from sqlalchemy import create_engine, event
from sqlalchemy.orm import sessionmaker, Session
from sqlalchemy.pool import QueuePool

logger = logging.getLogger(__name__)

_DATABASE_URL = os.environ.get(
    "DATABASE_URL",
    "postgresql://app_user:app_pass@localhost:5432/bi_platform",
)

_engine = create_engine(
    _DATABASE_URL,
    poolclass=QueuePool,
    pool_size=10,
    max_overflow=20,
    pool_timeout=30,
    pool_recycle=1800,
    echo=False,
)

_SessionLocal = sessionmaker(bind=_engine, autocommit=False, autoflush=False)

@event.listens_for(_engine, "connect")
def _set_search_path(dbapi_conn, connection_record):
    
    cursor = dbapi_conn.cursor()
    cursor.execute("SET search_path TO bi, public")
    cursor.close()

def get_db_session() -> Session:
    session = _SessionLocal()
    return session

def get_db_session_ctx() -> Generator[Session, None, None]:
    session = _SessionLocal()
    try:
        yield session
        session.commit()
    except Exception:
        session.rollback()
        raise
    finally:
        session.close()

def check_connection() -> bool:
    
    try:
        with _engine.connect() as conn:
            from sqlalchemy import text
            conn.execute(text("SELECT 1"))
        return True
    except Exception as e:
        logger.error("数据库连接检查失败: %s", str(e))
        return False

def dispose_engine():
    
    _engine.dispose()
    logger.info("数据库连接池已释放")
