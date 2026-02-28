"""
Download Service - Handles file serving operations
SINK: Serves files with user-controlled paths via flask.send_file
"""
import os
from flask import send_file, jsonify
from models.download_log import DownloadLog

BASE_DIR = '/var/www/downloads'

class DownloadService:
    def __init__(self):
        self.download_log = DownloadLog()

    def serve_file(self, file_path):
        """
        SINK: Path traversal via file_path parameter
        Uses flask.send_file with os.path.join and unsanitized input
        """
        # VULNERABILITY: os.path.join does not prevent traversal
        # if file_path starts with '/', it overrides BASE_DIR entirely
        # if file_path contains '../', it escapes the base directory
        full_path = os.path.join(BASE_DIR, file_path)

        self.download_log.log_access(full_path, 'download')

        try:
            # VULNERABILITY: send_file with user-controlled path
            return send_file(full_path)

        except FileNotFoundError:
            return jsonify({"error": "File not found"}), 404
        except Exception as e:
            return jsonify({"error": str(e)}), 500
