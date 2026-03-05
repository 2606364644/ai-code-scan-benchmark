import re

class InputValidator:
    def sanitize_basic(self, input_string):
        if not input_string:
            return ""

        sanitized = re.sub(r'<[^>]+>', '', input_string)

        sanitized = sanitized.strip()

        return sanitized

    def is_valid_email(self, email):
        
        pattern = r'^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$'
        return re.match(pattern, email) is not None
