

import io
import logging
from typing import Tuple, Optional

logger = logging.getLogger(__name__)

AVATAR_SIZE_THUMBNAIL = "thumbnail"
AVATAR_SIZE_SMALL = "small"
AVATAR_SIZE_MEDIUM = "medium"
AVATAR_SIZE_LARGE = "large"

ALLOWED_AVATAR_SIZES = {
    AVATAR_SIZE_THUMBNAIL,
    AVATAR_SIZE_SMALL,
    AVATAR_SIZE_MEDIUM,
    AVATAR_SIZE_LARGE,
}

def generate_thumbnail(image_data: bytes) -> bytes:
    
    return _do_resize(image_data, 32, 32)

def generate_small(image_data: bytes) -> bytes:
    
    return _do_resize(image_data, 64, 64)

def generate_medium(image_data: bytes) -> bytes:
    
    return _do_resize(image_data, 128, 128)

def generate_large(image_data: bytes) -> bytes:
    
    return _do_resize(image_data, 256, 256)

def _do_resize(image_data: bytes, width: int, height: int) -> bytes:
    
    try:
        from PIL import Image
        img = Image.open(io.BytesIO(image_data))

        if img.mode in ("RGBA", "LA", "P"):
            img = img.convert("RGBA")
            background = Image.new("RGBA", img.size, (255, 255, 255, 0))
            background.paste(img, mask=img.split()[3] if img.mode == "RGBA" else None)
            img = background
        else:
            img = img.convert("RGB")
        img = img.resize((width, height), Image.LANCZOS)
        output = io.BytesIO()
        img.save(output, format="PNG", optimize=True)
        return output.getvalue()
    except ImportError:
        logger.warning("Pillow 未安装，返回原始数据")
        return image_data
    except Exception as e:
        raise ValueError(f"图片缩放失败: {str(e)}")

SIZE_PRESETS = {
    AVATAR_SIZE_THUMBNAIL: generate_thumbnail,
    AVATAR_SIZE_SMALL: generate_small,
    AVATAR_SIZE_MEDIUM: generate_medium,
    AVATAR_SIZE_LARGE: generate_large,
}

class ResizeService:
    

    def resize(self, image_data: bytes, avatar_size: str) -> Tuple[bytes, int, int]:
        if avatar_size not in ALLOWED_AVATAR_SIZES:
            raise ValueError(
                f"不支持的尺寸: {avatar_size!r}，允许值: {sorted(ALLOWED_AVATAR_SIZES)}"
            )

        resize_fn = SIZE_PRESETS[avatar_size]
        resized_data = resize_fn(image_data)

        width, height = self._get_dimensions(resized_data)
        logger.debug("图片缩放完成: size=%s, %dx%d, bytes=%d", avatar_size, width, height, len(resized_data))
        return resized_data, width, height

    def _get_dimensions(self, image_data: bytes) -> Tuple[int, int]:
        
        try:
            from PIL import Image
            img = Image.open(io.BytesIO(image_data))
            return img.size
        except Exception:
            return 0, 0

    def get_preset_dimensions(self, avatar_size: str) -> Optional[Tuple[int, int]]:
        
        _preset_dims = {
            AVATAR_SIZE_THUMBNAIL: (32, 32),
            AVATAR_SIZE_SMALL: (64, 64),
            AVATAR_SIZE_MEDIUM: (128, 128),
            AVATAR_SIZE_LARGE: (256, 256),
        }
        return _preset_dims.get(avatar_size)
