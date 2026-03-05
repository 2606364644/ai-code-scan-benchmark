import os
from flask import send_file, jsonify
from models.asset_log import AssetLog

BASE_DIR = '/var/www/assets'

class AssetService:
    def __init__(self):
        self.asset_log = AssetLog()

    def serve_asset(self, asset_path):

        full_path = os.path.join(BASE_DIR, asset_path)

        self.asset_log.log_access(full_path, 'download')

        try:

            return send_file(full_path)

        except FileNotFoundError:
            return jsonify({"error": }), 404
        except Exception as e:
            return jsonify({"error": str(e)}), 500
