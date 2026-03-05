from flask import Flask, request, jsonify
from routes.admin import AdminController

app = Flask(__name__)
admin_controller = AdminController()

@app.route('/api/admin/system/ping', methods=['POST'])
def ping_host():
    data = request.get_json()
    hostname = data.get('hostname', '')
    count = data.get('count', 4)

    result = admin_controller.execute_ping(hostname, count)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5004)
