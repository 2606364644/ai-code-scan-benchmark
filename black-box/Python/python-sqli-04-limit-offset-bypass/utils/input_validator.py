"""
Input Validator - Validates user input
WEAK VALIDATION: Only checks type, not content
"""
import re

class InputValidator:
    def validate_pagination(self, limit, offset):
        """
        WEAK VALIDATION: Only checks if looks like a number
        Doesn't prevent SQL injection payloads
        """
        # Check if limit looks numeric (weak check)
        if not self.looks_like_number(str(limit)):
            return {
                'valid': False,
                'message': 'Limit must be numeric'
            }

        # Check if offset looks numeric (weak check)
        if not self.looks_like_number(str(offset)):
            return {
                'valid': False,
                'message': 'Offset must be numeric'
            }

        return {'valid': True}

    def looks_like_number(self, value):
        """
        WEAK VALIDATION: Simple regex that can be bypassed
        Allows patterns like "10 UNION SELECT..."
        """
        # This regex is too permissive
        # It passes if the string STARTS with a digit
        # But allows arbitrary content after
        if not value:
            return False

        # VULNERABILITY: Only checks if it starts with a digit
        # "10 UNION SELECT" would pass this check
        return bool(re.match(r'^\d+', value))

    def is_safe_string(self, value):
        """
        WEAK VALIDATION: Basic string safety check
        Only blocks obvious SQL keywords
        """
        if not isinstance(value, str):
            return False

        # Simple blacklist (easily bypassed)
        dangerous_patterns = ['DROP', 'DELETE', 'INSERT', 'UPDATE', 'EXEC']

        value_upper = value.upper()
        for pattern in dangerous_patterns:
            if pattern in value_upper:
                return False

        return True

    def validate_numeric_range(self, start, end):
        """
        Validates numeric range
        More strict than pagination validation
        """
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
        """
        WEAK VALIDATION: Checks if valid SQL identifier
        Only allows alphanumeric and underscore
        But doesn't prevent all injection scenarios
        """
        if not identifier:
            return False

        # Allow alphanumeric and underscore only
        return bool(re.match(r'^[a-zA-Z_][a-zA-Z0-9_]*$', identifier))

    def sanitize_for_like(self, value):
        """
        Escapes LIKE wildcards but doesn't prevent injection
        """
        if not isinstance(value, str):
            return value

        # Escape LIKE wildcards
        value = value.replace('%', '\\%')
        value = value.replace('_', '\\_')

        return value
