"""
Path Helper - Provides weak path utilities
Does NOT prevent path traversal
"""

class PathHelper:
    def get_file_extension(self, filename):
        """Extract file extension"""
        if '.' in filename:
            return filename.rsplit('.', 1)[-1].lower()
        return ''

    def get_basename(self, path):
        """Get base filename from path"""
        return path.split('/')[-1].split('\\')[-1]

    def validate_length(self, path, max_length=200):
        """
        Validate path length only
        WEAKNESS: Only checks length, no path traversal prevention
        """
        if not path:
            return False, "Path is required"
        if len(path) > max_length:
            return False, f"Path too long (max {max_length} characters)"
        return True, None
