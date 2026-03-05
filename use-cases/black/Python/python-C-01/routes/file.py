from services.file import FileService

class FileController:
    def __init__(self):
        self.file_service = FileService()

    def get_file_content(self, filename):
        if not filename:
            return {"error": }

        if len(filename) > 200:
            return {"error": }

        content = self.file_service.read_file(filename)

        if content is None:
            return {"error": }

        return {
            "success": True,
            "filename": filename,
            "content": content
        }
