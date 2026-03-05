

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any

TASK_STATUS_QUEUED = "queued"
TASK_STATUS_PROCESSING = "processing"
TASK_STATUS_DONE = "done"
TASK_STATUS_FAILED = "failed"
TASK_STATUS_CANCELLED = "cancelled"

MEDIA_TYPE_VIDEO = "video"
MEDIA_TYPE_AUDIO = "audio"

ALLOWED_VIDEO_FORMATS = {"mp4", "webm", "avi", "mov"}
ALLOWED_AUDIO_FORMATS = {"mp3", "aac", "ogg", "flac", "wav"}
ALLOWED_OUTPUT_FORMATS = ALLOWED_VIDEO_FORMATS | ALLOWED_AUDIO_FORMATS

ALLOWED_RESOLUTIONS = {"360p", "480p", "720p", "1080p", "2160p"}

ALLOWED_VIDEO_CODECS = {"libx264", "libx265", "libvpx-vp9"}

ALLOWED_AUDIO_CODECS = {"aac", "libmp3lame", "libvorbis", "flac"}

@dataclass
class TranscodeOptions:
    
    output_format: str
    video_codec: Optional[str] = None
    audio_codec: Optional[str] = None
    resolution: Optional[str] = None
    video_bitrate: Optional[str] = None
    audio_bitrate: Optional[str] = None
    fps: Optional[int] = None
    start_time: Optional[float] = None
    duration: Optional[float] = None
    extra_flags: Dict[str, str] = field(default_factory=dict)

@dataclass
class TranscodeTask:
    
    task_id: str
    user_id: str
    source_path: str
    output_path: str
    media_type: str
    options: TranscodeOptions
    status: str = TASK_STATUS_QUEUED
    progress: int = 0
    error_message: Optional[str] = None
    created_at: float = field(default_factory=time.time)
    started_at: Optional[float] = None
    completed_at: Optional[float] = None
    ffmpeg_command: Optional[List[str]] = None
    output_size_bytes: Optional[int] = None

    def start(self):
        self.status = TASK_STATUS_PROCESSING
        self.started_at = time.time()

    def complete(self, output_size: int):
        self.status = TASK_STATUS_DONE
        self.progress = 100
        self.output_size_bytes = output_size
        self.completed_at = time.time()

    def fail(self, error: str):
        self.status = TASK_STATUS_FAILED
        self.error_message = error
        self.completed_at = time.time()
