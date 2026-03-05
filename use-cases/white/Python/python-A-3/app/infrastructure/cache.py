

import os
import json
import logging
from typing import Any, Optional

import redis

logger = logging.getLogger(__name__)

_REDIS_URL = os.environ.get("REDIS_URL", "redis://localhost:6379/0")
_CACHE_TTL_DEFAULT = int(os.environ.get("CACHE_TTL_SECONDS", "300"))

_redis_pool = redis.ConnectionPool.from_url(
    _REDIS_URL,
    max_connections=20,
    decode_responses=True,
)

def get_redis_client() -> redis.Redis:
    
    return redis.Redis(connection_pool=_redis_pool)

def cache_get(key: str) -> Optional[Any]:
    client = get_redis_client()
    try:
        raw = client.get(key)
        if raw is None:
            return None
        return json.loads(raw)
    except redis.RedisError as e:
        logger.warning("缓存读取失败: key=%s, error=%s", key, str(e))
        return None
    except json.JSONDecodeError as e:
        logger.warning("缓存数据反序列化失败: key=%s, error=%s", key, str(e))
        return None

def cache_set(key: str, value: Any, ttl: int = _CACHE_TTL_DEFAULT) -> bool:
    client = get_redis_client()
    try:
        serialized = json.dumps(value, ensure_ascii=False, default=str)
        client.setex(key, ttl, serialized)
        return True
    except redis.RedisError as e:
        logger.warning("缓存写入失败: key=%s, error=%s", key, str(e))
        return False
    except (TypeError, ValueError) as e:
        logger.warning("缓存数据序列化失败: key=%s, error=%s", key, str(e))
        return False

def cache_delete(key: str) -> bool:
    
    client = get_redis_client()
    try:
        client.delete(key)
        return True
    except redis.RedisError as e:
        logger.warning("缓存删除失败: key=%s, error=%s", key, str(e))
        return False

def cache_flush_pattern(pattern: str) -> int:
    client = get_redis_client()
    deleted = 0
    try:
        cursor = 0
        while True:
            cursor, keys = client.scan(cursor=cursor, match=pattern, count=100)
            if keys:
                client.delete(*keys)
                deleted += len(keys)
            if cursor == 0:
                break
    except redis.RedisError as e:
        logger.warning("批量缓存清理失败: pattern=%s, error=%s", pattern, str(e))
    return deleted

def check_redis_connection() -> bool:
    
    try:
        client = get_redis_client()
        client.ping()
        return True
    except redis.RedisError as e:
        logger.error("Redis 连接检查失败: %s", str(e))
        return False
