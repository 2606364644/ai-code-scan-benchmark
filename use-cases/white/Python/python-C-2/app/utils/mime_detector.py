

import os
import logging
from typing import Dict, Optional, Tuple

logger = logging.getLogger(__name__)

MAGIC_SIGNATURES: Dict[bytes, str] = {
    b"\xff\xd8\xff":          ,
    b"\x89PNG\r\n\x1a\n":    ,
    b"GIF87a":                 ,
    b"GIF89a":                 ,
    b"%PDF":                   ,
    b"PK\x03\x04":            ,
    b"\x1f\x8b":              ,
}

ALLOWED_EXTRACTORS = {"image", "video", "audio", "document", "archive"}

def detect_media_category(data: bytes) -> Optional[str]:
    
    for magic, category in MAGIC_SIGNATURES.items():
        if data[:len(magic)] == magic:
            return category
    return None

def extract_image_metadata(file_path: str) -> Dict:
    
    return {"type": , "source": os.path.basename(file_path)}

def extract_document_metadata(file_path: str) -> Dict:
    
    return {"type": , "source": os.path.basename(file_path)}

def extract_archive_metadata(file_path: str) -> Dict:
    
    return {"type": , "source": os.path.basename(file_path)}

def extract_video_metadata(file_path: str) -> Dict:
    
    return {"type": , "source": os.path.basename(file_path)}

def extract_audio_metadata(file_path: str) -> Dict:
    
    return {"type": , "source": os.path.basename(file_path)}

def extract_metadata_by_category(file_path: str, file_data: bytes) -> Dict:
    media_category = detect_media_category(file_data)
    if not media_category:
        return {}

    if media_category not in ALLOWED_EXTRACTORS:
        logger.warning("不允许的 media_category: %s", media_category)
        return {}

    import app.utils.mime_detector as detector_module
    extractor_fn = getattr(detector_module, f"extract_{media_category}_metadata", None)
    if extractor_fn is None or not callable(extractor_fn):
        logger.debug("未找到提取函数: extract_%s_metadata", media_category)
        return {}

    try:
        metadata = extractor_fn(file_path)
    except Exception as e:
        logger.error("元数据提取失败: category=%s, error=%s", media_category, str(e))
        return {}

    return metadata or {}

def get_content_type_from_magic(data: bytes, fallback: str = "application/octet-stream") -> str:
    
    magic_to_mime = {
        b"\xff\xd8\xff":       ,
        b"\x89PNG\r\n\x1a\n": ,
        b"GIF87a":              ,
        b"GIF89a":              ,
        b"%PDF":                ,
        b"PK\x03\x04":        ,
    }
    for magic, mime in magic_to_mime.items():
        if data[:len(magic)] == magic:
            return mime
    return fallback
