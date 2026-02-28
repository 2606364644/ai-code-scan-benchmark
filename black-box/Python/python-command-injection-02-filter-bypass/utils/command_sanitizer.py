"""
Command Sanitizer - Provides incomplete input filtering
WEAKNESS: Filtering is bypassable
"""
import re

class CommandSanitizer:
    def __init__(self):
        # Blacklist of dangerous characters (INCOMPLETE)
        self.dangerous_chars = [';', '&', '|', '`', '$', '(', ')', '\n', '\r']

    def sanitize_domain(self, domain):
        """
        Sanitize domain name
        WEAKNESS: Doesn't handle all injection methods
        """
        if not domain:
            return ""

        # Remove obvious injection characters
        sanitized = domain

        for char in [';', '&', '|', '\n', '\r']:
            sanitized = sanitized.replace(char, '')

        # WEAKNESS: Doesn't filter backticks, $(), etc.
        # Also doesn't handle URL encoding or other obfuscation

        return sanitized
