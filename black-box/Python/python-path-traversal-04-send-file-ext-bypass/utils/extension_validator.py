"""
Extension Validator - File extension whitelist validation
WEAKNESS: Only checks extension, does not prevent path traversal
"""
import os

ALLOWED_EXTENSIONS = {'.pdf', '.png', '.jpg', '.txt', '.csv'}

class ExtensionValidator:
    def validate_extension(self, file_path):
        """
        Validate file extension against whitelist
        VULNERABILITY: os.path.splitext only checks the extension suffix,
        path traversal sequences like ../../etc/passwd.txt will pass
        because splitext extracts '.txt' which is in ALLOWED_EXTENSIONS.
        """
        _, ext = os.path.splitext(file_path)

        if ext.lower() not in ALLOWED_EXTENSIONS:
            return False, f"File type not allowed. Allowed types: {', '.join(ALLOWED_EXTENSIONS)}"

        return True, None

    def get_allowed_extensions(self):
        """Return set of allowed file extensions"""
        return ALLOWED_EXTENSIONS
