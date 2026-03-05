

import logging as log

try:
    from jsonschema import validate, ValidationError
    _JSONSCHEMA_AVAILABLE = True
except ImportError:
    _JSONSCHEMA_AVAILABLE = False
    log.warning('jsonschema 未安装，将使用内置简单校验')

def validate_market_request(data: dict, schema: dict) -> str:
    if not isinstance(data, dict):
        return "请求体必须为 JSON 对象"

    if _JSONSCHEMA_AVAILABLE:
        return _validate_with_jsonschema(data, schema)

    return _validate_builtin(data, schema)

def _validate_with_jsonschema(data: dict, schema: dict) -> str:
    try:
        validate(instance=data, schema=schema)
        return ""
    except ValidationError as e:
        return e.message

def _validate_builtin(data: dict, schema: dict) -> str:
    properties = schema.get('properties', {})
    required = schema.get('required', [])

    for field in required:
        if field not in data:
            return f"缺少必填字段: {field}"

    for field, field_schema in properties.items():
        if field not in data:
            continue
        value = data[field]

        field_type = field_schema.get('type')
        if field_type == 'string' and not isinstance(value, str):
            return f"{field} 必须为字符串"
        if field_type == 'integer' and not isinstance(value, int):
            return f"{field} 必须为整数"
        if field_type == 'number' and not isinstance(value, (int, float)):
            return f"{field} 必须为数字"

        enum_vals = field_schema.get('enum')
        if enum_vals is not None and value not in enum_vals:
            return f"{field} 不在允许的枚举值范围内: {enum_vals}"

        if field_type == 'string':
            max_len = field_schema.get('maxLength')
            if max_len and len(value) > max_len:
                return f"{field} 长度超过限制 {max_len}"

        if field_type in ('integer', 'number'):
            minimum = field_schema.get('minimum')
            maximum = field_schema.get('maximum')
            if minimum is not None and value < minimum:
                return f"{field} 不能小于 {minimum}"
            if maximum is not None and value > maximum:
                return f"{field} 不能大于 {maximum}"

    additional = schema.get('additionalProperties', True)
    if additional is False:
        allowed_keys = set(properties.keys())
        extra = set(data.keys()) - allowed_keys
        if extra:
            return f"不允许的额外字段: {extra}"

    return ""
