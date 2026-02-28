"""
Document Controller - Handles document operations with partial validation
"""
from services.document import DocumentService
from utils.path_validator import PathValidator

class DocumentController:
    def __init__(self):
        self.document_service = DocumentService()
        self.validator = PathValidator()
        self.base_path = 'documents'

    def get_document(self, doc_name):
        """
        Propagation: Validates path but can be bypassed
        """
        if not doc_name:
            return {"error": "Document name is required"}

        # Partial defense: Check for obvious traversal patterns
        if not self.validator.is_safe_path(doc_name):
            return {"error": "Invalid document name"}

        # Check file extension
        if not self.validator.has_allowed_extension(doc_name, ['.txt', '.pdf', '.docx', '.md']):
            return {"error": "File type not allowed"}

        # Read document
        content = self.document_service.read_document(self.base_path, doc_name)

        if content is None:
            return {"error": "Document not found"}

        return {
            "success": True,
            "document": doc_name,
            "content": content
        }
