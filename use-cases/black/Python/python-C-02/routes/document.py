from services.document import DocumentService
from utils.path_validator import PathValidator

class DocumentController:
    def __init__(self):
        self.document_service = DocumentService()
        self.validator = PathValidator()
        self.base_path = 'documents'

    def get_document(self, doc_name):
        if not doc_name:
            return {"error": }

        if not self.validator.is_safe_path(doc_name):
            return {"error": }

        if not self.validator.has_allowed_extension(doc_name, ['.txt', '.pdf', '.docx', '.md']):
            return {"error": }

        content = self.document_service.read_document(self.base_path, doc_name)

        if content is None:
            return {"error": }

        return {
            "success": True,
            "document": doc_name,
            "content": content
        }
