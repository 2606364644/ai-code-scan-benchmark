from flask import Flask, request, jsonify
from routes.download import DownloadController

app = Flask(__name__)
download_controller = DownloadController()

@app.route('/api/downloads/get', methods=['GET'])
def get_file():
    file_path = request.args.get('file_path', '')

    return download_controller.download_file(file_path)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5010)
