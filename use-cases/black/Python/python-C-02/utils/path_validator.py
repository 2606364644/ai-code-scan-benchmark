import os

class PathValidator:
    def __init__(self):
        self.blocked_patterns = ['../', '..\\', '/../', '\\..\\']

    def is_safe_path(self, path):
        if not path:
            return False

        for pattern in self.blocked_patterns:
            if pattern in path:
                return False

        return True

    def has_allowed_extension(self, filename, allowed_extensions):
        ext = os.path.splitext(filename)[1].lower()
        return ext in allowed_extensions
