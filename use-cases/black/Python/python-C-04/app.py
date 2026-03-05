from flask import Flask, request, jsonify
from routes.asset import AssetController

app = Flask(__name__)
asset_controller = AssetController()

@app.route('/api/assets/download', methods=['GET'])
def download_asset():
    asset_path = request.args.get('asset_path', '')

    return asset_controller.get_asset(asset_path)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5011)
