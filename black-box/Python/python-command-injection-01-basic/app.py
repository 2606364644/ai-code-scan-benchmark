"""
Command Injection Test Case 01 - Basic (No Defense)
OS Command Injection in system administration features
"""
from flask import Flask, request, jsonify
from routes.admin import AdminController

app = Flask(__name__)
admin_controller = AdminController()

@app.route('/api/admin/system/ping', methods=['POST'])
def ping_host():
    """
    Entry point: Network diagnostic tool
    Vulnerability: Command injection via hostname
    """
    data = request.get_json()
    hostname = data.get('hostname', '')
    count = data.get('count', 4)

    # Source: User-controlled hostname
    result = admin_controller.execute_ping(hostname, count)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5004)
