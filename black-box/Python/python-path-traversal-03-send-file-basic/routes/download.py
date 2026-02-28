"""
Download Controller - Handles file download operations
"""
from flask import jsonify
from services.download import DownloadService
from models.download_log import DownloadLog

class DownloadController:
    def __init__(self):
        self.download_service = DownloadService()
        self.download_log = DownloadLog()

    def download_file(self, file_path):
        """
        Propagation: Minimal validation before serving file
        """
        if not file_path:
            return jsonify({"error": "file_path is required"}), 400

        # Weak validation - only checks length
        if len(file_path) > 200:
            return jsonify({"error": "file_path too long"}), 400

        self.download_log.log_download(file_path)

        # Pass to service layer
        return self.download_service.serve_file(file_path)
