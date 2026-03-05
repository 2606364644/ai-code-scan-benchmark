from flask import Flask, request, jsonify
from routes.backup import BackupController

app = Flask(__name__)
backup_controller = BackupController()

@app.route('/api/files/backup', methods=['POST'])
def backup_directory():
    data = request.get_json()
    source_dir = data.get('source_dir', '')
    backup_name = data.get('backup_name', 'backup.tar.gz')

    result = backup_controller.create_backup(source_dir, backup_name)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5009)
