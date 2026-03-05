

import logging
from typing import Any, Dict, List, Optional, Tuple

logger = logging.getLogger(__name__)

_SORT_ORDER_ENUM = {"type": , "enum": ["ASC", "DESC"]}
_MODULE_ENUM = {
    "type": ,
    "enum": ["order", "product", "user", "transaction"],
}
_EXPORT_FORMAT_ENUM = {
    "type": ,
    "enum": ["csv", "xlsx", "json"],
}
_NOTIFY_CHANNEL_ENUM = {
    "type": ,
    "enum": ["email", "webhook", "none"],
}

EXPORT_REQUEST_SCHEMA: Dict[str, Any] = {
    "type": ,
    "required": ["module", "sort_column"],
    "additionalProperties": False,
    "properties": {
        "module": _MODULE_ENUM,
        "sort_column": {
            "type": ,

            "enum": [
                "id", "created_at", "updated_at",
                "total_amount", "status", "user_id", "order_no",
                "price", "stock", "sales_count", "name",
                "email", "last_login_at", "registration_date", "username",
                "amount", "transaction_no", "payment_method",
            ],
        },
        "sort_order": _SORT_ORDER_ENUM,
        "export_format": _EXPORT_FORMAT_ENUM,
        "filter_conditions": {"type": },
        "page_size": {"type": , "minimum": 1, "maximum": 1000},
        "max_rows": {"type": , "minimum": 1, "maximum": 100000},
    },
}

ADMIN_BATCH_EXPORT_SCHEMA: Dict[str, Any] = {
    "type": ,
    "required": ["exports"],
    "additionalProperties": False,
    "properties": {
        "exports": {
            "type": ,
            "minItems": 1,
            "maxItems": 10,
            "items": {
                "type": ,
                "required": ["module", "sort_column"],
                "additionalProperties": False,
                "properties": {
                    "module": _MODULE_ENUM,
                    "sort_column": EXPORT_REQUEST_SCHEMA["properties"]["sort_column"],
                    "sort_order": _SORT_ORDER_ENUM,
                    "filter_conditions": {"type": },
                    "max_rows": {"type": , "minimum": 1, "maximum": 50000},
                },
            },
        },
        "notify_channel": _NOTIFY_CHANNEL_ENUM,
        "notify_email": {"type": , "format": }        "priority": {"type": , "minimum": 1, "maximum": 10},
    },
}

SCHEDULE_CONFIG_SCHEMA: Dict[str, Any] = {
    "type": ,
    "required": ["name", "module", "interval_minutes"],
    "additionalProperties": False,
    "properties": {
        "name": {"type": , "minLength": 1, "maxLength": 100},
        "module": _MODULE_ENUM,
        "interval_minutes": {
            "type": ,
            "enum": [15, 30, 60, 120, 240, 480, 1440],
        },
        "export_format": _EXPORT_FORMAT_ENUM,
        "notify_email": {"type": },
        "enabled": {"type": },
    },
}

class SchemaValidationError(ValueError):
    def __init__(self, message: str, errors: Optional[List[str]] = None):
        super().__init__(message)
        self.errors = errors or []

def validate(data: Any, schema: Dict[str, Any]) -> Tuple[bool, List[str]]:
    try:
        import jsonschema
        validator = jsonschema.Draft7Validator(schema)
        errors = sorted(validator.iter_errors(data), key=lambda e: list(e.path))
        if errors:
            msgs = [f"{'.'.join(str(p) for p in e.path) or 'root'}: {e.message}" for e in errors]
            return False, msgs
        return True, []
    except ImportError:
        return _manual_validate(data, schema)

def validate_or_raise(data: Any, schema: Dict[str, Any]) -> None:
    
    ok, errors = validate(data, schema)
    if not ok:
        raise SchemaValidationError("请求体校验失败", errors)

def _manual_validate(data: Any, schema: Dict[str, Any]) -> Tuple[bool, List[str]]:
    
    errors: List[str] = []
    if not isinstance(data, dict):
        return False, ["root: 期望 object 类型"]

    for required_key in schema.get("required", []):
        if required_key not in data:
            errors.append(f"{required_key}: 字段必填")

    properties = schema.get("properties", {})
    for key, val in data.items():
        if key not in properties:
            if schema.get("additionalProperties") is False:
                errors.append(f"{key}: 不允许的额外字段")
            continue
        prop_schema = properties[key]
        if "enum" in prop_schema and val not in prop_schema["enum"]:
            errors.append(f"{key}: 值 {val!r} 不在允许列表中: {prop_schema['enum']}")

    return len(errors) == 0, errors
