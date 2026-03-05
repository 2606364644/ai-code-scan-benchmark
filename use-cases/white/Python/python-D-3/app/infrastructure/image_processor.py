

import io
import logging
from typing import Tuple, Optional

logger = logging.getLogger(__name__)

SUPPORTED_OUTPUT_FORMATS = {"JPEG", "PNG", "GIF", "WEBP"}

MAX_SAFE_PIXELS = 50_000_000
MAX_SAFE_DIMENSION = 8000

def _check_image_bomb(img) -> None:
    
    width, height = img.size
    if width > MAX_SAFE_DIMENSION or height > MAX_SAFE_DIMENSION:
        raise ValueError(f"图片尺寸超过安全限制: {width}x{height}")
    if width * height > MAX_SAFE_PIXELS:
        raise ValueError(f"图片像素总数超过安全限制: {width * height}")

def open_image(data: bytes):
    
    try:
        from PIL import Image

        img = Image.open(io.BytesIO(data))
        img.verify()

        img = Image.open(io.BytesIO(data))
        _check_image_bomb(img)
        return img
    except ImportError:
        raise RuntimeError("Pillow 未安装，无法处理图片")
    except Exception as e:
        raise ValueError(f"图片打开失败: {str(e)}")

def resize_image(data: bytes, width: int, height: int, output_format: str = "PNG") -> bytes:
    if output_format not in SUPPORTED_OUTPUT_FORMATS:
        raise ValueError(f"不支持的输出格式: {output_format}")

    if not (1 <= width <= MAX_SAFE_DIMENSION) or not (1 <= height <= MAX_SAFE_DIMENSION):
        raise ValueError(f"无效的目标尺寸: {width}x{height}")

    try:
        from PIL import Image
        img = open_image(data)

        if img.mode not in ("RGB", "RGBA", "L", "LA"):
            img = img.convert("RGBA" if output_format == "PNG" else "RGB")

        img = img.resize((width, height), Image.LANCZOS)

        output = io.BytesIO()
        save_kwargs = {"format": output_format, "optimize": True}
        if output_format == "JPEG":
            save_kwargs["quality"] = 85
            if img.mode == "RGBA":
                img = img.convert("RGB")
        img.save(output, **save_kwargs)
        return output.getvalue()
    except ValueError:
        raise
    except Exception as e:
        raise ValueError(f"图片缩放处理失败: {str(e)}")

def get_image_info(data: bytes) -> Tuple[int, int, str]:
    try:
        from PIL import Image
        img = Image.open(io.BytesIO(data))
        _check_image_bomb(img)
        return img.width, img.height, (img.format or "UNKNOWN").upper()
    except ImportError:
        raise RuntimeError("Pillow 未安装")
    except Exception as e:
        raise ValueError(f"读取图片信息失败: {str(e)}")

def convert_to_png(data: bytes) -> bytes:
    
    return resize_image(
        data,
        *get_image_info(data)[:2],
        output_format="PNG",
    )

def strip_exif(data: bytes) -> bytes:
    
    try:
        from PIL import Image
        img = Image.open(io.BytesIO(data))
        _check_image_bomb(img)
        output = io.BytesIO()

        img_format = img.format or "PNG"
        if img_format not in SUPPORTED_OUTPUT_FORMATS:
            img_format = "PNG"
        img.save(output, format=img_format)
        return output.getvalue()
    except Exception as e:
        logger.warning("EXIF 剥离失败，返回原始数据: %s", str(e))
        return data
