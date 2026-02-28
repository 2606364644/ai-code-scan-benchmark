"""
Input Validator - Provides weak validation that doesn't prevent SQL injection
"""
import re

class InputValidator:
    def sanitize_basic(self, input_string):
        """
        Weak sanitization - only removes obvious script tags
        Does NOT prevent SQL injection
        """
        if not input_string:
            return ""

        # Only removes HTML tags - insufficient for SQL injection
        sanitized = re.sub(r'<[^>]+>', '', input_string)

        # Trim whitespace
        sanitized = sanitized.strip()

        return sanitized

    def is_valid_email(self, email):
        """Basic email validation"""
        pattern = r'^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$'
        return re.match(pattern, email) is not None
