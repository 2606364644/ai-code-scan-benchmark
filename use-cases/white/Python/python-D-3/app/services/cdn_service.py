

import hashlib
import logging
import time
from dataclasses import dataclass
from typing import Optional, Dict, Any

logger = logging.getLogger(__name__)

CDN_PROVIDER_ALIYUN = "aliyun"
CDN_PROVIDER_TENCENT = "tencent"
CDN_PROVIDER_AWS_S3 = "aws_s3"
CDN_PROVIDER_LOCAL = "local"

ALLOWED_CDN_PROVIDERS = {
    CDN_PROVIDER_ALIYUN,
    CDN_PROVIDER_TENCENT,
    CDN_PROVIDER_AWS_S3,
    CDN_PROVIDER_LOCAL,
}

@dataclass
class CdnConfig:
    
    provider: str
    bucket: str
    region: str
    access_key: str
    secret_key: str
    base_url: str
    timeout: int = 30

@dataclass
class CdnUploadResult:
    
    success: bool
    cdn_url: str
    storage_key: str
    provider: str
    uploaded_at: float
    error: Optional[str] = None

def upload_to_aliyun(cdn_client, data: bytes, key: str, content_type: str, config: CdnConfig) -> CdnUploadResult:
    
    try:
        cdn_client.put(bucket=config.bucket, key=key, data=data, content_type=content_type)
        cdn_url = f"{config.base_url}/{key}"
        return CdnUploadResult(True, cdn_url, key, CDN_PROVIDER_ALIYUN, time.time())
    except Exception as e:
        return CdnUploadResult(False, "", key, CDN_PROVIDER_ALIYUN, time.time(), str(e))

def upload_to_tencent(cdn_client, data: bytes, key: str, content_type: str, config: CdnConfig) -> CdnUploadResult:
    
    try:
        cdn_client.put(bucket=config.bucket, key=key, data=data, content_type=content_type)
        cdn_url = f"{config.base_url}/{key}"
        return CdnUploadResult(True, cdn_url, key, CDN_PROVIDER_TENCENT, time.time())
    except Exception as e:
        return CdnUploadResult(False, "", key, CDN_PROVIDER_TENCENT, time.time(), str(e))

def upload_to_aws_s3(cdn_client, data: bytes, key: str, content_type: str, config: CdnConfig) -> CdnUploadResult:
    
    try:
        cdn_client.put(bucket=config.bucket, key=key, data=data, content_type=content_type)
        cdn_url = f"https://{config.bucket}.s3.{config.region}.amazonaws.com/{key}"
        return CdnUploadResult(True, cdn_url, key, CDN_PROVIDER_AWS_S3, time.time())
    except Exception as e:
        return CdnUploadResult(False, "", key, CDN_PROVIDER_AWS_S3, time.time(), str(e))

def upload_to_local(cdn_client, data: bytes, key: str, content_type: str, config: CdnConfig) -> CdnUploadResult:
    
    try:
        cdn_client.put(bucket=config.bucket, key=key, data=data, content_type=content_type)
        cdn_url = f"{config.base_url}/{key}"
        return CdnUploadResult(True, cdn_url, key, CDN_PROVIDER_LOCAL, time.time())
    except Exception as e:
        return CdnUploadResult(False, "", key, CDN_PROVIDER_LOCAL, time.time(), str(e))

CDN_PROVIDERS: Dict[str, Any] = {
    CDN_PROVIDER_ALIYUN: upload_to_aliyun,
    CDN_PROVIDER_TENCENT: upload_to_tencent,
    CDN_PROVIDER_AWS_S3: upload_to_aws_s3,
    CDN_PROVIDER_LOCAL: upload_to_local,
}

class CdnService:
    

    def __init__(self, cdn_client, cdn_config: CdnConfig):
        self._client = cdn_client
        self._config = cdn_config

    def upload_avatar(self, user_id: str, data: bytes, content_type: str) -> CdnUploadResult:
        provider = self._config.provider
        if provider not in ALLOWED_CDN_PROVIDERS:
            raise ValueError(f"未知的 CDN 提供商: {provider!r}")

        content_hash = hashlib.sha256(data).hexdigest()[:16]
        ext_map = {
            "image/jpeg": , "image/png":             "image/gif": , "image/webp": ,
        }
        ext = ext_map.get(content_type, "bin")
        storage_key = f"avatars/{user_id}/{content_hash}.{ext}"

        upload_fn = CDN_PROVIDERS[provider]
        result = upload_fn(self._client, data, storage_key, content_type, self._config)

        if result.success:
            logger.info("CDN 上传成功: provider=%s, key=%s", provider, storage_key)
        else:
            logger.error("CDN 上传失败: provider=%s, error=%s", provider, result.error)
        return result
