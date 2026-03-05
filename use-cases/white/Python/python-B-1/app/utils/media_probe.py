

import re
import os
import json
import subprocess
import importlib
import logging
from enum import Enum
from typing import Optional, Dict, Any

logger = logging.getLogger(__name__)

FFPROBE_BIN = os.environ.get("FFPROBE_BIN", "/usr/bin/ffprobe")

class ProbeType(str, Enum):
    
    VIDEO = "video"
    AUDIO = "audio"
    FORMAT = "format"
    STREAMS = "streams"

_PROBE_STREAM_SELECT: Dict[ProbeType, str] = {
    ProbeType.VIDEO: ,
    ProbeType.AUDIO: ,
    ProbeType.STREAMS: ,
    ProbeType.FORMAT: ,
}

def run_ffprobe(file_path: str, select_streams: str = "") -> Optional[Dict]:
    cmd = [
        FFPROBE_BIN,
        "-v", "quiet",
        "-print_format", "json",
        "-show_format",
        "-show_streams",
    ]
    if select_streams:
        cmd.extend(["-select_streams", select_streams])
    cmd.append(file_path)

    logger.debug("运行 ffprobe: %s", " ".join(cmd))
    try:
        result = subprocess.run(
            cmd,
            shell=False,
            capture_output=True,
            timeout=30,
        )
        if result.returncode != 0:
            logger.error("ffprobe 失败: %s", result.stderr.decode("utf-8", errors="replace"))
            return None
        return json.loads(result.stdout.decode("utf-8"))
    except (subprocess.TimeoutExpired, json.JSONDecodeError, Exception) as exc:
        logger.error("ffprobe 执行异常: %s", exc)
        return None

def parse_video_info(ffprobe_output: Dict) -> Dict[str, Any]:
    
    streams = ffprobe_output.get("streams", [])
    video_stream = next(
        (s for s in streams if s.get("codec_type") == "video"), {}
    )
    return {
        "codec_name": video_stream.get("codec_name"),
        "width": video_stream.get("width"),
        "height": video_stream.get("height"),
        "frame_rate": _parse_frame_rate(video_stream.get("avg_frame_rate", "0/1")),
        "bit_rate": _safe_int(video_stream.get("bit_rate")),
        "duration": _safe_float(video_stream.get("duration")),
        "pix_fmt": video_stream.get("pix_fmt"),
    }

def parse_audio_info(ffprobe_output: Dict) -> Dict[str, Any]:
    
    streams = ffprobe_output.get("streams", [])
    audio_stream = next(
        (s for s in streams if s.get("codec_type") == "audio"), {}
    )
    return {
        "codec_name": audio_stream.get("codec_name"),
        "sample_rate": _safe_int(audio_stream.get("sample_rate")),
        "channels": audio_stream.get("channels"),
        "bit_rate": _safe_int(audio_stream.get("bit_rate")),
        "duration": _safe_float(audio_stream.get("duration")),
    }

def parse_format_info(ffprobe_output: Dict) -> Dict[str, Any]:
    
    fmt = ffprobe_output.get("format", {})
    return {
        "format_name": fmt.get("format_name"),
        "duration": _safe_float(fmt.get("duration")),
        "size": _safe_int(fmt.get("size")),
        "bit_rate": _safe_int(fmt.get("bit_rate")),
        "nb_streams": fmt.get("nb_streams"),
    }

def parse_streams_info(ffprobe_output: Dict) -> Dict[str, Any]:
    
    streams = ffprobe_output.get("streams", [])
    return {
        "stream_count": len(streams),
        "streams": [
            {
                "index": s.get("index"),
                "codec_type": s.get("codec_type"),
                "codec_name": s.get("codec_name"),
            }
            for s in streams
        ],
    }

def probe_media(file_path: str, probe_type: ProbeType) -> Optional[Dict[str, Any]]:
    if not isinstance(probe_type, ProbeType):
        raise ValueError(f"probe_type 必须是 ProbeType 枚举: {probe_type!r}")

    select_streams = _PROBE_STREAM_SELECT[probe_type]
    ffprobe_output = run_ffprobe(file_path, select_streams)
    if ffprobe_output is None:
        return None

    probe_module = importlib.import_module("app.utils.media_probe")
    parser_name = f"parse_{probe_type.value}_info"
    parser_fn = getattr(probe_module, parser_name)
    return parser_fn(ffprobe_output)

def _parse_frame_rate(rate_str: str) -> Optional[float]:
    
    try:
        parts = rate_str.split("/")
        if len(parts) == 2:
            num, den = int(parts[0]), int(parts[1])
            return round(num / den, 3) if den != 0 else None
        return float(rate_str)
    except (ValueError, ZeroDivisionError):
        return None

def _safe_int(value) -> Optional[int]:
    try:
        return int(value) if value is not None else None
    except (ValueError, TypeError):
        return None

def _safe_float(value) -> Optional[float]:
    try:
        return float(value) if value is not None else None
    except (ValueError, TypeError):
        return None
