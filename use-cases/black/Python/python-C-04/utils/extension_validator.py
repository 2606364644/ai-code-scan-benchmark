import os

ALLOWED_EXTENSIONS = {'.pdf', '.png', '.jpg', '.txt', '.csv'}

class ExtensionValidator:
    def validate_extension(self, file_path):
        _, ext = os.path.splitext(file_path)

        if ext.lower() not in ALLOWED_EXTENSIONS:
            return False, f"File type not allowed. Allowed types: {', '.join(ALLOWED_EXTENSIONS)}"

        return True, None

    def get_allowed_extensions(self):
        
        return ALLOWED_EXTENSIONS
