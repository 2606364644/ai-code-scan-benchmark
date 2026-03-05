from models.file_access_log import FileAccessLog

class FileService:
    def __init__(self):
        self.access_log = FileAccessLog()

    def read_file(self, filepath):
        self.access_log.log_access(filepath, 'read')

        try:

            with open(filepath, 'r', encoding='utf-8') as f:
                content = f.read()
            return content

        except FileNotFoundError:
            return None
        except Exception as e:
            print(f"Error reading file: {e}")
            return None
