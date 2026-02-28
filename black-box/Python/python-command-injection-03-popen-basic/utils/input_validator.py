"""
Input Validator - Provides weak input validation
Does NOT prevent command injection
"""

class InputValidator:
    def validate_length(self, value, max_length=200):
        """
        Validate input length only
        WEAKNESS: Only checks length, no content validation
        """
        if not value:
            return False, "Value is required"

        if len(value) > max_length:
            return False, f"Value too long (max {max_length} characters)"

        return True, None

    def sanitize_filename(self, name):
        """
        Minimal filename sanitization
        WEAKNESS: Does not prevent command injection characters
        """
        if not name:
            return ""

        # Only strip leading/trailing whitespace
        return name.strip()
