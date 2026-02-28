"""
Archive Controller - Handles file archiving operations
"""
from services.archive import ArchiveService
from models.archive_log import ArchiveLog

class ArchiveController:
    def __init__(self):
        self.archive_service = ArchiveService()
        self.archive_log = ArchiveLog()

    def create_archive(self, directory_name, output_name):
        """
        Propagation: Minimal validation before executing archive command
        """
        if not directory_name:
            return {"error": "Directory name is required"}

        # Weak validation - only checks length
        if len(directory_name) > 200:
            return {"error": "Directory name too long"}

        if not output_name:
            output_name = 'archive.tar.gz'

        # Pass to service layer
        result = self.archive_service.compress_directory(directory_name, output_name)

        self.archive_log.log_archive(directory_name, output_name)

        return {
            "success": True,
            "directory": directory_name,
            "output": output_name,
            "result": result
        }
