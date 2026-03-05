

import logging
from typing import Set, Optional, Dict

from app.models.log_entry import REGISTERED_SERVICES

logger = logging.getLogger(__name__)

class ServiceRegistry:

    _cache: Optional[Set[str]] = None
    _cache_version: int = 0

    _runtime_services: Dict[str, str] = {}

    def __init__(self):

        self._services = set(REGISTERED_SERVICES) | set(self._runtime_services.keys())

    def get_allowed_services(self) -> Set[str]:
        return frozenset(self._services)

    def is_registered(self, service_name: str) -> bool:
        if not service_name or not isinstance(service_name, str):
            return False
        return service_name in self._services

    def register_service(self, service_name: str, description: str = "") -> bool:
        import re
        _pattern = re.compile(r'^[a-zA-Z][a-zA-Z0-9\-]{1,63}$')
        if not _pattern.match(service_name):
            logger.warning("拒绝注册格式非法的服务名: %r", service_name)
            return False

        if service_name in self._services:
            logger.info("服务已存在，跳过注册: %r", service_name)
            return True

        self._services.add(service_name)
        self.__class__._runtime_services[service_name] = description
        logger.info("新服务注册成功: %r", service_name)
        return True

    def list_services(self) -> list:
        
        return sorted(self._services)
