import re

class CommandSanitizer:
    def __init__(self):

        self.dangerous_chars = [';', '&', '|', '`', '$', '(', ')', '\n', '\r']

    def sanitize_domain(self, domain):
        if not domain:
            return ""

        sanitized = domain

        for char in [';', '&', '|', '\n', '\r']:
            sanitized = sanitized.replace(char, '')

        return sanitized
