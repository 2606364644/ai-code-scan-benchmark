

import time
from dataclasses import dataclass, field
from typing import Optional, Dict, Any

SUB_STATUS_ACTIVE = "active"
SUB_STATUS_PAUSED = "paused"
SUB_STATUS_UNSUBSCRIBED = "unsubscribed"

REFRESH_STRATEGY_ADAPTIVE = "adaptive"
REFRESH_STRATEGY_FIXED = "fixed"
REFRESH_STRATEGY_MANUAL = "manual"

ALLOWED_REFRESH_STRATEGIES = {
    REFRESH_STRATEGY_ADAPTIVE,
    REFRESH_STRATEGY_FIXED,
    REFRESH_STRATEGY_MANUAL,
}

@dataclass
class FeedSubscription:
    

    sub_id: str
    user_id: str
    feed_url: str
    label: str = ""
    folder: str = "default"
    status: str = SUB_STATUS_ACTIVE
    notify_on_update: bool = False
    refresh_strategy: str = REFRESH_STRATEGY_ADAPTIVE
    fixed_interval_minutes: int = 60
    subscribed_at: float = field(default_factory=time.time)
    last_read_at: Optional[float] = None
    unread_count: int = 0
    extra: Dict[str, Any] = field(default_factory=dict)

    def is_active(self) -> bool:
        return self.status == SUB_STATUS_ACTIVE

    def pause(self) -> None:
        self.status = SUB_STATUS_PAUSED

    def resume(self) -> None:
        self.status = SUB_STATUS_ACTIVE

    def unsubscribe(self) -> None:
        self.status = SUB_STATUS_UNSUBSCRIBED

    def increment_unread(self, count: int = 1) -> None:
        self.unread_count = max(0, self.unread_count + count)

    def reset_unread(self) -> None:
        self.unread_count = 0
        self.last_read_at = time.time()

    def to_dict(self) -> Dict[str, Any]:
        return {
            "sub_id": self.sub_id,
            "user_id": self.user_id,
            "feed_url": self.feed_url,
            "label": self.label,
            "folder": self.folder,
            "status": self.status,
            "notify_on_update": self.notify_on_update,
            "refresh_strategy": self.refresh_strategy,
            "fixed_interval_minutes": self.fixed_interval_minutes,
            "subscribed_at": self.subscribed_at,
            "last_read_at": self.last_read_at,
            "unread_count": self.unread_count,
        }

    @classmethod
    def from_dict(cls, data: Dict[str, Any]) -> "FeedSubscription":
        return cls(
            sub_id=data["sub_id"],
            user_id=data["user_id"],
            feed_url=data["feed_url"],
            label=data.get("label", ""),
            folder=data.get("folder", "default"),
            status=data.get("status", SUB_STATUS_ACTIVE),
            notify_on_update=data.get("notify_on_update", False),
            refresh_strategy=data.get("refresh_strategy", REFRESH_STRATEGY_ADAPTIVE),
            fixed_interval_minutes=data.get("fixed_interval_minutes", 60),
            subscribed_at=data.get("subscribed_at", time.time()),
            last_read_at=data.get("last_read_at"),
            unread_count=data.get("unread_count", 0),
            extra=data.get("extra", {}),
        )
