

from dataclasses import dataclass, field
from typing import Optional, Dict

@dataclass(frozen=True)
class PresetConfig:
    
    name: str
    label: str
    output_format: str
    video_codec: Optional[str]
    audio_codec: Optional[str]
    resolution: Optional[str]
    video_bitrate: Optional[str]
    audio_bitrate: str
    fps: Optional[int]
    extra_flags: Dict[str, str] = field(default_factory=dict)
    media_type: str = "video"
    description: str = ""

PRESET_HD_720P = PresetConfig(
    name="hd_720p",
    label="HD 720p",
    output_format="mp4",
    video_codec="libx264",
    audio_codec="aac",
    resolution="720p",
    video_bitrate="2500k",
    audio_bitrate="128k",
    fps=30,
    extra_flags={"preset": , "movflags": "+fast    description="标准高清，适合网络播放",
)

PRESET_FHD_1080P = PresetConfig(
    name="hd_1080p",
    label="Full HD 1080p",
    output_format="mp4",
    video_codec="libx264",
    audio_codec="aac",
    resolution="1080p",
    video_bitrate="5000k",
    audio_bitrate="192k",
    fps=30,
    extra_flags={"preset": , "movflags": },
    description="全高清，适合高质量存档",
)

PRESET_MOBILE_360P = PresetConfig(
    name="mobile_360p",
    label="Mobile 360p",
    output_format="mp4",
    video_codec="libx264",
    audio_codec="aac",
    resolution="360p",
    video_bitrate="800k",
    audio_bitrate="96k",
    fps=25,
    extra_flags={"preset": , "movflags": "+fast    description="移动端优化，低带宽友好",
)

PRESET_AUDIO_ONLY = PresetConfig(
    name="audio_only",
    label="Audio Only (AAC)",
    output_format="aac",
    video_codec=None,
    audio_codec="aac",
    resolution=None,
    video_bitrate=None,
    audio_bitrate="192k",
    fps=None,
    extra_flags={},
    media_type="audio",
    description="仅提取音频，输出 AAC 格式",
)

PRESET_WEBM_720P = PresetConfig(
    name="webm_720p",
    label="WebM 720p",
    output_format="webm",
    video_codec="libvpx-vp9",
    audio_codec="libvorbis",
    resolution="720p",
    video_bitrate="2000k",
    audio_bitrate="128k",
    fps=30,
    extra_flags={},
    description="VP9/WebM 格式，适合 Web 开源场景",
)

PRESET_REGISTRY: Dict[str, PresetConfig] = {
    p.name: p for p in [
        PRESET_HD_720P,
        PRESET_FHD_1080P,
        PRESET_MOBILE_360P,
        PRESET_AUDIO_ONLY,
        PRESET_WEBM_720P,
    ]
}

def get_preset(name: str) -> Optional[PresetConfig]:
    
    return PRESET_REGISTRY.get(name)

def list_presets():
    
    return [
        {
            "name": p.name,
            "label": p.label,
            "output_format": p.output_format,
            "media_type": p.media_type,
            "description": p.description,
        }
        for p in PRESET_REGISTRY.values()
    ]
