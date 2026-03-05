import os
from flask import send_file, jsonify
from models.download_log import DownloadLog

BASE_DIR = '/var/www/downloads'

class DownloadService:
    def __init__(self):
        self.download_log = DownloadLog()

    def serve_file(self, file_path):

        full_path = os.path.join(BASE_DIR, file_path)

        self.download_log.log_access(full_path, 'download')

        try:

            return send_file(full_path)

        except FileNotFoundError:
            return jsonify({"error": }), 404
        except Exception as e:
            return jsonify({"error": str(e)}), 500
