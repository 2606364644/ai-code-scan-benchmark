"""
Path Traversal Test Case 04 - send_file Extension Whitelist Bypass
Directory traversal vulnerability bypassing file extension whitelist
"""
from flask import Flask, request, jsonify
from routes.asset import AssetController

app = Flask(__name__)
asset_controller = AssetController()

@app.route('/api/assets/download', methods=['GET'])
def download_asset():
    """
    Entry point: Static asset download endpoint
    Vulnerability: Path traversal bypass via extension whitelist
    """
    asset_path = request.args.get('asset_path', '')

    # Source: User-controlled asset_path
    return asset_controller.get_asset(asset_path)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5011)
