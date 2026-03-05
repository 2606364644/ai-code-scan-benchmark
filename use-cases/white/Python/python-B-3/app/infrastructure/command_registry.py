

import os
import logging
from typing import Optional, Dict, List

logger = logging.getLogger(__name__)

_COMMAND_CANDIDATES: Dict[str, List[str]] = {
    "ping": [
        "/bin/ping",
        "/usr/bin/ping",
    ],
    "traceroute": [
        "/usr/sbin/traceroute",
        "/usr/bin/traceroute",
        "/bin/traceroute",
    ],
    "dig": [
        "/usr/bin/dig",
        "/usr/local/bin/dig",
    ],
    "nslookup": [
        "/usr/bin/nslookup",
        "/usr/local/bin/nslookup",
    ],
    "curl_check": [
        "/usr/bin/curl",
        "/usr/local/bin/curl",
    ],
    "curl_headers": [
        "/usr/bin/curl",
        "/usr/local/bin/curl",
    ],
    "port_check": [
        "/usr/bin/nc",
        "/bin/nc",
        "/usr/local/bin/nc",
    ],
}

REGISTERED_TOOLS = frozenset(_COMMAND_CANDIDATES.keys())

class CommandRegistry:

    def __init__(self):
        self._resolved: Dict[str, str] = {}
        self._unavailable: set = set()
        self._resolve_all()

    def _resolve_all(self) -> None:
        
        for tool_name, candidates in _COMMAND_CANDIDATES.items():
            resolved = None
            for path in candidates:
                if os.path.isfile(path) and os.access(path, os.X_OK):
                    resolved = path
                    break
            if resolved:
                self._resolved[tool_name] = resolved
                logger.debug("命令注册: %s -> %s", tool_name, resolved)
            else:
                self._unavailable.add(tool_name)
                logger.warning("命令未找到: %s，候选路径: %s", tool_name, candidates)

    def get_binary(self, tool_name: str) -> Optional[str]:
        if tool_name not in REGISTERED_TOOLS:
            logger.warning("尝试获取未注册工具: %r", tool_name)
            return None
        return self._resolved.get(tool_name)

    def is_available(self, tool_name: str) -> bool:
        
        return tool_name in self._resolved

    def list_available(self) -> List[str]:
        
        return list(self._resolved.keys())

    def list_unavailable(self) -> List[str]:
        
        return list(self._unavailable)

    def get_all_binaries(self) -> Dict[str, str]:
        
        return dict(self._resolved)

_registry_instance: CommandRegistry = None

def get_registry() -> CommandRegistry:
    global _registry_instance
    if _registry_instance is None:
        _registry_instance = CommandRegistry()
    return _registry_instance
