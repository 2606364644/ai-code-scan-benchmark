from flask import Flask, request, jsonify
from routes.file import FileController

app = Flask(__name__)
file_controller = FileController()

@app.route('/api/files/read', methods=['GET'])
def read_file():
    filename = request.args.get('filename', '')

    result = file_controller.get_file_content(filename)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5006)
