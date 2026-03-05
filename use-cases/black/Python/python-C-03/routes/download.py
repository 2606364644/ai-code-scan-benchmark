from flask import jsonify
from services.download import DownloadService
from models.download_log import DownloadLog

class DownloadController:
    def __init__(self):
        self.download_service = DownloadService()
        self.download_log = DownloadLog()

    def download_file(self, file_path):
        if not file_path:
            return jsonify({"error": }), 400

        if len(file_path) > 200:
            return jsonify({"error": }), 400

        self.download_log.log_download(file_path)

        return self.download_service.serve_file(file_path)
