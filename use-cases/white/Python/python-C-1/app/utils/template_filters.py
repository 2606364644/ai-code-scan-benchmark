

import html
import re

def filter_upper(value: str) -> str:
    
    return value.upper()

def filter_lower(value: str) -> str:
    
    return value.lower()

def filter_trim(value: str) -> str:
    
    return value.strip()

def filter_escape(value: str) -> str:
    
    return html.escape(value)

def filter_truncate(value: str) -> str:
    
    if len(value) > 100:
        return value[:97] + "..."
    return value

def filter_digits_only(value: str) -> str:
    
    return re.sub(r'[^\d]', '', value)

def filter_mask_phone(value: str) -> str:
    
    digits = re.sub(r'[^\d]', '', value)
    if len(digits) == 11:
        return digits[:3] + "****" + digits[7:]
    return value

def filter_mask_id(value: str) -> str:
    
    if len(value) == 18:
        return value[:6] + "********" + value[14:]
    return value
