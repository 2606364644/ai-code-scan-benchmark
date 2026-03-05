import re
from services.archive import ArchiveService
from models.archive_log import ArchiveLog

class ArchiveController:
    def __init__(self):
        self.archive_service = ArchiveService()
        self.archive_log = ArchiveLog()

    def create_archive(self, directory_name, output_name):
        if not directory_name:
            return {"error": }

        if len(directory_name) > 200:
            return {"error": }

        if not output_name:
            output_name = 'archive.tar.gz'

        if not re.match(r'^[a-zA-Z0-9._-]+$', output_name):
            return {"error": }

        result = self.archive_service.compress_directory(directory_name, output_name)

        self.archive_log.log_archive(directory_name, output_name)

        return {
            "success": True,
            "directory": directory_name,
            "output": output_name,
            "result": result
        }
