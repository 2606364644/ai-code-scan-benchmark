import re
from services.backup import BackupService
from utils.path_validator import PathValidator
from models.backup_log import BackupLog

class BackupController:
    def __init__(self):
        self.backup_service = BackupService()
        self.path_validator = PathValidator()
        self.backup_log = BackupLog()

    def create_backup(self, source_dir, backup_name):
        if not source_dir:
            return {"error": }

        is_valid, error = self.path_validator.validate_path(source_dir)
        if not is_valid:
            return {"error": error}

        if not backup_name:
            backup_name = 'backup.tar.gz'

        if not re.match(r'^[a-zA-Z0-9._-]+$', backup_name):
            return {"error": }

        result = self.backup_service.backup_directory(source_dir, backup_name)

        self.backup_log.log_backup(source_dir, backup_name)

        return {
            "success": True,
            "source": source_dir,
            "backup": backup_name,
            "result": result
        }
