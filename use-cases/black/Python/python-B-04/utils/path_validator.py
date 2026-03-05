import re

class PathValidator:
    def validate_path(self, path):
        if not path:
            return False, "Path is required"

        if not re.match(r'^[a-zA-Z0-9_./ -]+', path):
            return False, "Path contains invalid characters"

        return True, None

    def normalize_path(self, path):
        
        if not path:
            return ""
        return path.strip()
