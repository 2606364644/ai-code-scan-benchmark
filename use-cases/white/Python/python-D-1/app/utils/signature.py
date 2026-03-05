

import hmac
import hashlib
import time
import logging
from typing import Optional, Tuple

logger = logging.getLogger(__name__)

SIGNATURE_ALGORITHM = "sha256"

TIMESTAMP_TOLERANCE_SECONDS = 300

def generate_signature(payload_bytes: bytes, secret: str) -> str:
    if not secret:
        raise ValueError("签名密钥不能为空")
    mac = hmac.new(
        secret.encode("utf-8"),
        payload_bytes,
        hashlib.sha256,
    )
    return mac.hexdigest()

def build_signature_header(payload_bytes: bytes, secret: str) -> str:
    hex_digest = generate_signature(payload_bytes, secret)
    return f"{SIGNATURE_ALGORITHM}={hex_digest}"

def verify_signature(
    payload_bytes: bytes,
    secret: str,
    received_signature: str,
) -> Tuple[bool, str]:
    if not received_signature:
        return False, "签名头为空"

    if "=" in received_signature:
        algo, _, sig_value = received_signature.partition("=")
        if algo != SIGNATURE_ALGORITHM:
            return False, f"不支持的签名算法: {algo}"
    else:
        sig_value = received_signature

    expected = generate_signature(payload_bytes, secret)

    if not hmac.compare_digest(expected, sig_value):
        logger.warning("签名验证失败，可能存在内容篡改")
        return False, "签名不匹配"

    return True, ""

def generate_signed_timestamp() -> int:
    
    return int(time.time())

def verify_timestamp(
    timestamp: int,
    tolerance: int = TIMESTAMP_TOLERANCE_SECONDS,
) -> Tuple[bool, str]:
    now = int(time.time())
    delta = abs(now - timestamp)
    if delta > tolerance:
        return False, f"时间戳偏差过大: {delta}s，超过容忍范围 {tolerance}s"
    return True, ""

def compute_payload_hash(payload_bytes: bytes) -> str:
    
    return hashlib.sha256(payload_bytes).hexdigest()
