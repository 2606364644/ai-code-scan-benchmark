"""
Document Service - Handles document file operations
SINK: Path traversal despite partial validation
"""
import os
from models.access_tracker import AccessTracker

class DocumentService:
    def __init__(self):
        self.access_tracker = AccessTracker()

    def read_document(self, base_path, doc_name):
        """
        SINK: Path traversal via relative path
        Validation done earlier but can be bypassed
        """
        # Construct path
        # VULNERABILITY: Can still escape with encoded sequences
        full_path = os.path.join(base_path, doc_name)

        self.access_tracker.track_access(full_path, 'read')

        try:
            with open(full_path, 'r', encoding='utf-8') as f:
                content = f.read()
            return content
        except Exception as e:
            return None
