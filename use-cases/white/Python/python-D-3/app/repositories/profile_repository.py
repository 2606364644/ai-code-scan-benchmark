

import logging
from typing import Optional, List, Dict, Any

from app.models.user_profile import UserProfile

logger = logging.getLogger(__name__)

class ProfileRepository:
    

    def __init__(self):
        self._store: Dict[str, UserProfile] = {}
        self._user_index: Dict[str, str] = {}

    def save(self, profile: UserProfile) -> UserProfile:
        
        self._store[profile.profile_id] = profile
        self._user_index[profile.user_id] = profile.profile_id
        logger.debug("保存用户资料: profile_id=%s, user_id=%s", profile.profile_id, profile.user_id)
        return profile

    def find_by_id(self, profile_id: str) -> Optional[UserProfile]:
        
        return self._store.get(profile_id)

    def find_by_user_id(self, user_id: str) -> Optional[UserProfile]:
        
        profile_id = self._user_index.get(user_id)
        if not profile_id:
            return None
        return self._store.get(profile_id)

    def update(self, profile: UserProfile) -> UserProfile:
        
        if profile.profile_id not in self._store:
            raise ValueError(f"资料不存在: {profile.profile_id}")
        self._store[profile.profile_id] = profile
        logger.debug("更新用户资料: profile_id=%s", profile.profile_id)
        return profile

    def delete(self, profile_id: str) -> bool:
        
        profile = self._store.pop(profile_id, None)
        if profile:
            self._user_index.pop(profile.user_id, None)
            return True
        return False

    def list_by_visibility(self, visibility: str, limit: int = 20, offset: int = 0) -> List[UserProfile]:
        
        result = [
            p for p in self._store.values()
            if p.visibility == visibility
        ]
        result.sort(key=lambda p: p.created_at, reverse=True)
        return result[offset:offset + limit]

    def count_by_user(self, user_id: str) -> int:
        
        return 1 if user_id in self._user_index else 0

    def update_avatar(self, user_id: str, avatar_id: str, avatar_url: str) -> Optional[UserProfile]:
        
        profile = self.find_by_user_id(user_id)
        if not profile:
            return None
        profile.update_avatar(avatar_id, avatar_url)
        self.update(profile)
        return profile

    def exists(self, user_id: str) -> bool:
        return user_id in self._user_index
