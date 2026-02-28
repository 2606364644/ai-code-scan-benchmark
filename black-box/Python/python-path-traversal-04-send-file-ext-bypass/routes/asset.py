"""
Asset Controller - Handles static asset download operations
"""
from flask import jsonify
from services.asset import AssetService
from utils.extension_validator import ExtensionValidator
from models.asset_log import AssetLog

class AssetController:
    def __init__(self):
        self.asset_service = AssetService()
        self.ext_validator = ExtensionValidator()
        self.asset_log = AssetLog()

    def get_asset(self, asset_path):
        """
        Propagation: Extension whitelist validation before serving file
        """
        if not asset_path:
            return jsonify({"error": "asset_path is required"}), 400

        # Extension whitelist check - only validates file type, not the path itself
        is_valid, error = self.ext_validator.validate_extension(asset_path)
        if not is_valid:
            return jsonify({"error": error}), 400

        self.asset_log.log_request(asset_path)

        # Pass to service layer
        return self.asset_service.serve_asset(asset_path)
