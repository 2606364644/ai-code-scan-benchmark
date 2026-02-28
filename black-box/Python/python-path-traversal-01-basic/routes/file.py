"""
File Controller - Handles file operations
"""
from services.file import FileService

class FileController:
    def __init__(self):
        self.file_service = FileService()

    def get_file_content(self, filename):
        """
        Propagation: Reads file with minimal validation
        """
        if not filename:
            return {"error": "Filename is required"}

        # Weak validation - only checks if not empty
        if len(filename) > 200:
            return {"error": "Filename too long"}

        # Read file content
        content = self.file_service.read_file(filename)

        if content is None:
            return {"error": "File not found or cannot be read"}

        return {
            "success": True,
            "filename": filename,
            "content": content
        }
