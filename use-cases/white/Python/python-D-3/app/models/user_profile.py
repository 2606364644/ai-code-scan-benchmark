

import time
from dataclasses import dataclass, field
from typing import Optional

PROFILE_VISIBILITY_PUBLIC = "public"
PROFILE_VISIBILITY_PRIVATE = "private"
PROFILE_VISIBILITY_FRIENDS = "friends"

ALLOWED_VISIBILITIES = {
    PROFILE_VISIBILITY_PUBLIC,
    PROFILE_VISIBILITY_PRIVATE,
    PROFILE_VISIBILITY_FRIENDS,
}

@dataclass
class UserProfile:
    
    profile_id: str
    user_id: str
    display_name: str
    bio: Optional[str] = None
    avatar_id: Optional[str] = None
    avatar_url: Optional[str] = None
    website: Optional[str] = None
    location: Optional[str] = None
    visibility: str = PROFILE_VISIBILITY_PUBLIC
    is_verified: bool = False
    follower_count: int = 0
    following_count: int = 0
    created_at: float = field(default_factory=time.time)
    updated_at: float = field(default_factory=time.time)

    def update_avatar(self, avatar_id: str, avatar_url: str):
        self.avatar_id = avatar_id
        self.avatar_url = avatar_url
        self.updated_at = time.time()

    def update_display_name(self, display_name: str):
        if not display_name or not display_name.strip():
            raise ValueError("昵称不能为空")
        if len(display_name) > 64:
            raise ValueError("昵称不能超过 64 个字符")
        self.display_name = display_name.strip()
        self.updated_at = time.time()

    def update_bio(self, bio: Optional[str]):
        if bio and len(bio) > 500:
            raise ValueError("个人简介不能超过 500 个字符")
        self.bio = bio
        self.updated_at = time.time()

    def set_visibility(self, visibility: str):
        if visibility not in ALLOWED_VISIBILITIES:
            raise ValueError(f"无效的可见性设置: {visibility}")
        self.visibility = visibility
        self.updated_at = time.time()

    def to_dict(self, include_private: bool = False) -> dict:
        data = {
            "profile_id": self.profile_id,
            "user_id": self.user_id,
            "display_name": self.display_name,
            "bio": self.bio,
            "avatar_url": self.avatar_url,
            "visibility": self.visibility,
            "is_verified": self.is_verified,
            "follower_count": self.follower_count,
            "following_count": self.following_count,
        }
        if include_private:
            data.update({
                "website": self.website,
                "location": self.location,
                "created_at": self.created_at,
                "updated_at": self.updated_at,
            })
        return data
