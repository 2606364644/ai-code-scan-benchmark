"""
Command Injection Test Case 03 - os.popen Basic (Length Check Only)
OS Command Injection in file archiving feature
"""
from flask import Flask, request, jsonify
from routes.archive import ArchiveController

app = Flask(__name__)
archive_controller = ArchiveController()

@app.route('/api/files/archive', methods=['POST'])
def archive_directory():
    """
    Entry point: File archiving tool
    Vulnerability: Command injection via directory_name parameter
    """
    data = request.get_json()
    directory_name = data.get('directory_name', '')
    output_name = data.get('output_name', 'archive.tar.gz')

    # Source: User-controlled directory_name
    result = archive_controller.create_archive(directory_name, output_name)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5008)
