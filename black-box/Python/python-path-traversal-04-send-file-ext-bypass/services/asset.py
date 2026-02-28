"""
Asset Service - Handles static asset serving
SINK: Serves files with user-controlled paths via flask.send_file
"""
import os
from flask import send_file, jsonify
from models.asset_log import AssetLog

BASE_DIR = '/var/www/assets'

class AssetService:
    def __init__(self):
        self.asset_log = AssetLog()

    def serve_asset(self, asset_path):
        """
        SINK: Path traversal via asset_path parameter
        Uses flask.send_file with os.path.join and unsanitized input
        Extension whitelist check is bypassed by appending allowed extension
        after traversal sequences (e.g., ../../etc/passwd.txt)
        """
        # VULNERABILITY: os.path.join does not prevent traversal
        full_path = os.path.join(BASE_DIR, asset_path)

        self.asset_log.log_access(full_path, 'download')

        try:
            # VULNERABILITY: send_file with user-controlled path
            return send_file(full_path)

        except FileNotFoundError:
            return jsonify({"error": "Asset not found"}), 404
        except Exception as e:
            return jsonify({"error": str(e)}), 500
