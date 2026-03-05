
class PathHelper:
    def get_file_extension(self, filename):
        
        if '.' in filename:
            return filename.rsplit('.', 1)[-1].lower()
        return ''

    def get_basename(self, path):
        
        return path.split('/')[-1].split('\\')[-1]

    def validate_length(self, path, max_length=200):
        if not path:
            return False, "Path is required"
        if len(path) > max_length:
            return False, f"Path too long (max {max_length} characters)"
        return True, None
