

import re
import os
import logging
from typing import List, Optional, Tuple

from app.models.media_task import (
    TranscodeOptions,
    ALLOWED_OUTPUT_FORMATS,
    ALLOWED_VIDEO_CODECS,
    ALLOWED_AUDIO_CODECS,
    ALLOWED_RESOLUTIONS,
)

logger = logging.getLogger(__name__)

_BITRATE_PATTERN = re.compile(r'^\d{1,6}[km]?$', re.IGNORECASE)

_MIN_FPS = 1
_MAX_FPS = 120

_MAX_DURATION = 7200

_RESOLUTION_SIZE_MAP = {
    "360p": ,
    "480p": ,
    "720p": ,
    "1080p": ,
    "2160p": ,
}

_ALLOWED_EXTRA_FLAG_KEYS = {
    "crf",
    "preset",
    "movflags",
    "profile:v",
    "level",
}

_SAFE_FLAG_VALUE_PATTERN = re.compile(r'^[a-zA-Z0-9_.+\-]{1,32}$')

class FFmpegCommandBuildError(ValueError):
    pass

def _validate_bitrate(bitrate: str) -> str:
    
    if not _BITRATE_PATTERN.match(bitrate):
        raise FFmpegCommandBuildError(f"非法的比特率格式: {bitrate}")
    return bitrate.lower()

def _validate_extra_flags(flags: dict) -> List[str]:
    result = []
    for key, value in flags.items():
        if key not in _ALLOWED_EXTRA_FLAG_KEYS:
            raise FFmpegCommandBuildError(f"不允许的 FFmpeg 参数: -{key}")
        if not _SAFE_FLAG_VALUE_PATTERN.match(str(value)):
            raise FFmpegCommandBuildError(f"参数 -{key} 的值包含非法字符: {value}")
        result.extend([f"-{key}", str(value)])
    return result

def build_ffmpeg_command(
    input_path: str,
    output_path: str,
    options: TranscodeOptions,
    ffmpeg_bin: str = "/usr/bin/ffmpeg",
) -> Tuple[List[str], str]:

    output_format = options.output_format.lower()
    if output_format not in ALLOWED_OUTPUT_FORMATS:
        raise FFmpegCommandBuildError(f"不支持的输出格式: {output_format}")

    cmd = [
        ffmpeg_bin,
        "-y",
        "-hide_banner",
        "-loglevel", "warning",
        "-i", input_path,
    ]

    if options.video_codec:
        vc = options.video_codec.lower()
        if vc not in ALLOWED_VIDEO_CODECS:
            raise FFmpegCommandBuildError(f"不支持的视频编码: {vc}")
        cmd.extend(["-c:v", vc])
    else:
        cmd.extend(["-c:v", "copy"])

    if options.audio_codec:
        ac = options.audio_codec.lower()
        if ac not in ALLOWED_AUDIO_CODECS:
            raise FFmpegCommandBuildError(f"不支持的音频编码: {ac}")
        cmd.extend(["-c:a", ac])
    else:
        cmd.extend(["-c:a", "copy"])

    if options.resolution:
        res = options.resolution.lower()
        if res not in ALLOWED_RESOLUTIONS:
            raise FFmpegCommandBuildError(f"不支持的分辨率: {res}")
        size_str = _RESOLUTION_SIZE_MAP[res]
        cmd.extend(["-vf", f"scale={size_str}"])

    if options.video_bitrate:
        cmd.extend(["-b:v", _validate_bitrate(options.video_bitrate)])

    if options.audio_bitrate:
        cmd.extend(["-b:a", _validate_bitrate(options.audio_bitrate)])

    if options.fps is not None:
        fps = int(options.fps)
        if not (_MIN_FPS <= fps <= _MAX_FPS):
            raise FFmpegCommandBuildError(f"FPS 超出范围 [{_MIN_FPS}, {_MAX_FPS}]: {fps}")
        cmd.extend(["-r", str(fps)])

    if options.start_time is not None:
        st = float(options.start_time)
        if not (0 <= st <= _MAX_DURATION):
            raise FFmpegCommandBuildError(f"开始时间超出范围: {st}")
        cmd.extend(["-ss", str(st)])

    if options.duration is not None:
        dur = float(options.duration)
        if not (0 < dur <= _MAX_DURATION):
            raise FFmpegCommandBuildError(f"时长超出范围: {dur}")
        cmd.extend(["-t", str(dur)])

    if options.extra_flags:
        extra = _validate_extra_flags(options.extra_flags)
        cmd.extend(extra)

    cmd.extend(["-f", output_format])
    cmd.append(output_path)

    summary = " ".join(cmd)
    return cmd, summary

def estimate_output_size(
    input_size_bytes: int,
    options: TranscodeOptions,
) -> Optional[int]:
    if options.duration is not None and options.video_bitrate:
        try:
            vbr_str = options.video_bitrate.lower().rstrip("k")
            vbr_kbps = float(vbr_str) if vbr_str else 0
            abr_kbps = 128.0
            if options.audio_bitrate:
                abr_str = options.audio_bitrate.lower().rstrip("k")
                abr_kbps = float(abr_str) if abr_str else 128.0
            total_kbps = vbr_kbps + abr_kbps
            estimated = int(total_kbps * 1000 / 8 * options.duration)
            return estimated
        except (ValueError, TypeError):
            pass

    return int(input_size_bytes * 0.8) if input_size_bytes > 0 else None

def get_builder_version() -> str:
    
    return "ffmpeg-builder/2.1.0"
