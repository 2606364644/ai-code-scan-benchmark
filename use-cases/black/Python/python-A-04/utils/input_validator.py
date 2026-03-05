import re

class InputValidator:
    def validate_pagination(self, limit, offset):

        if not self.looks_like_number(str(limit)):
            return {
                'valid': False,
                'message': 
            }

        if not self.looks_like_number(str(offset)):
            return {
                'valid': False,
                'message': 
            }

        return {'valid': True}

    def looks_like_number(self, value):

        if not value:
            return False

        return bool(re.match(r'^\d+', value))

    def is_safe_string(self, value):
        if not isinstance(value, str):
            return False

        dangerous_patterns = ['DROP', 'DELETE', 'INSERT', 'UPDATE', 'EXEC']

        value_upper = value.upper()
        for pattern in dangerous_patterns:
            if pattern in value_upper:
                return False

        return True

    def validate_numeric_range(self, start, end):
        try:
            start_val = float(start)
            end_val = float(end)

            if start_val < 0 or end_val < 0:
                return False

            if start_val > end_val:
                return False

            return True
        except (ValueError, TypeError):
            return False

    def is_valid_identifier(self, identifier):
        if not identifier:
            return False

        return bool(re.match(r'^[a-zA-Z_][a-zA-Z0-9_]*$', identifier))

    def sanitize_for_like(self, value):
        if not isinstance(value, str):
            return value

        value = value.replace('%', '\\%')
        value = value.replace('_', '\\_')

        return value
