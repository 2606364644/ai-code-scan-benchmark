

import struct
import logging
from typing import Tuple, Optional

logger = logging.getLogger(__name__)

MAX_DIMENSION = 8000
MIN_DIMENSION = 8
MAX_FILE_SIZE = 10 * 1024 * 1024
MAX_GIF_FRAMES = 200

ALLOWED_FORMATS = {"jpeg", "png", "gif", "webp", "bmp"}

def validate_jpeg_specific(data: bytes) -> None:
    
    if len(data) < 4:
        raise ValueError("JPEG 文件过短")
    if not (data[0] == 0xFF and data[1] == 0xD8):
        raise ValueError("JPEG 魔数校验失败")
    if not (data[-2] == 0xFF and data[-1] == 0xD9):
        logger.debug("JPEG 文件末尾标记缺失（可能截断）")

def validate_png_specific(data: bytes) -> None:
    
    if len(data) < 24:
        raise ValueError("PNG 文件过短")
    png_sig = b"\x89PNG\r\n\x1a\n"
    if data[:8] != png_sig:
        raise ValueError("PNG 魔数校验失败")

    width = struct.unpack(">I", data[16:20])[0]
    height = struct.unpack(">I", data[20:24])[0]
    if width > MAX_DIMENSION or height > MAX_DIMENSION:
        raise ValueError(f"PNG 尺寸超过限制: {width}x{height}")
    if width < MIN_DIMENSION or height < MIN_DIMENSION:
        raise ValueError(f"PNG 尺寸过小: {width}x{height}")

def validate_gif_specific(data: bytes) -> None:
    
    if len(data) < 6:
        raise ValueError("GIF 文件过短")
    header = data[:6]
    if header not in (b"GIF87a", b"GIF89a"):
        raise ValueError("GIF 魔数校验失败")

    frame_count = data.count(b"\x00\x21\xF9\x04")
    if frame_count > MAX_GIF_FRAMES:
        raise ValueError(f"GIF 帧数超过限制: {frame_count} > {MAX_GIF_FRAMES}")

def validate_webp_specific(data: bytes) -> None:
    
    if len(data) < 12:
        raise ValueError("WebP 文件过短")
    if data[:4] != b"RIFF":
        raise ValueError("WebP RIFF 头校验失败")
    if data[8:12] != b"WEBP":
        raise ValueError("WebP 标记校验失败")

def validate_bmp_specific(data: bytes) -> None:
    
    if len(data) < 26:
        raise ValueError("BMP 文件过短")
    if data[:2] not in (b"BM", b"BA", b"CI", b"CP", b"IC", b"PT"):
        raise ValueError("BMP 魔数校验失败")

    width = struct.unpack("<i", data[18:22])[0]
    height = abs(struct.unpack("<i", data[22:26])[0])
    if width > MAX_DIMENSION or height > MAX_DIMENSION:
        raise ValueError(f"BMP 尺寸超过限制: {width}x{height}")

def validate_image(data: bytes, image_format: str) -> Tuple[bool, str]:
    if not data:
        return False, "图片数据为空"

    if len(data) > MAX_FILE_SIZE:
        return False, f"图片超过大小限制 {MAX_FILE_SIZE} 字节"

    if image_format not in ALLOWED_FORMATS:
        return False, f"不支持的图片格式: {image_format}"

    try:

        import app.utils.image_validator as validator_module
        validate_fn = getattr(validator_module, f"validate_{image_format}_specific", None)
        if validate_fn:
            validate_fn(data)
    except ValueError as e:
        return False, str(e)
    except Exception as e:
        logger.error("图片专项校验异常: format=%s, error=%s", image_format, str(e))
        return False, f"图片校验异常: {str(e)}"

    return True, ""

def detect_format_from_magic(data: bytes) -> Optional[str]:
    
    if len(data) < 12:
        return None
    if data[:2] == b"\xff\xd8":
        return "jpeg"
    if data[:8] == b"\x89PNG\r\n\x1a\n":
        return "png"
    if data[:6] in (b"GIF87a", b"GIF89a"):
        return "gif"
    if data[:4] == b"RIFF" and data[8:12] == b"WEBP":
        return "webp"
    if data[:2] == b"BM":
        return "bmp"
    return None
