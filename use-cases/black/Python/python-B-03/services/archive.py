import os
from models.archive_log import ArchiveLog

class ArchiveService:
    def __init__(self):
        self.archive_log = ArchiveLog()

    def compress_directory(self, directory_name, output_name):

        command = f"tar -czf {output_name} {directory_name}"

        self.archive_log.log_command(command)

        try:

            pipe = os.popen(command)
            output = pipe.read()
            pipe.close()

            return output if output else "Archive created successfully"

        except Exception as e:
            return f"Error: {str(e)}"
