"""
Input Formatter - Provides weak input formatting
Does NOT prevent command injection
"""

class InputFormatter:
    def format_number(self, value):
        """Format number parameter"""
        try:
            return int(value)
        except (ValueError, TypeError):
            return 4  # Default value

    def remove_newlines(self, text):
        """
        Remove newlines from input
        WEAKNESS: Only removes newlines, doesn't prevent command injection
        """
        if not text:
            return ""

        # Remove line breaks
        cleaned = text.replace('\n', '').replace('\r', '')

        return cleaned

    def trim_whitespace(self, text):
        """Trim leading/trailing whitespace"""
        if not text:
            return ""

        return text.strip()
