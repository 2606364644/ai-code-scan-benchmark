"""
Path Validator - Provides incomplete path validation
WEAKNESS: Various bypass methods exist
"""
import os

class PathValidator:
    def __init__(self):
        self.blocked_patterns = ['../', '..\\', '/../', '\\..\\']

    def is_safe_path(self, path):
        """
        Check if path is safe
        WEAKNESS: Only checks for literal '../' sequences
        """
        if not path:
            return False

        # Check for obvious traversal patterns
        for pattern in self.blocked_patterns:
            if pattern in path:
                return False

        # WEAKNESS: Misses many bypass techniques:
        # - URL encoding: %2e%2e%2f
        # - Double encoding: %252e%252e%252f
        # - Unicode: ..%c0%af
        # - Absolute paths: /etc/passwd
        # - Windows UNC: \\server\share
        # - Mixed encodings: ..%5c

        return True

    def has_allowed_extension(self, filename, allowed_extensions):
        """
        Check file extension
        WEAKNESS: Extension check doesn't prevent directory traversal
        """
        ext = os.path.splitext(filename)[1].lower()
        return ext in allowed_extensions
