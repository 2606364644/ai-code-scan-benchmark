"""
Command Injection Test Case 02 - Filter Bypass (Partial Defense)
Command injection with incomplete input filtering
"""
from flask import Flask, request, jsonify
from routes.tools import ToolsController

app = Flask(__name__)
tools_controller = ToolsController()

@app.route('/api/tools/dns/lookup', methods=['POST'])
def dns_lookup():
    """
    Entry point: DNS lookup tool
    Vulnerability: Incomplete character filtering
    """
    data = request.get_json()
    domain = data.get('domain', '')
    record_type = data.get('type', 'A')

    # Source: User-controlled domain
    result = tools_controller.perform_dns_lookup(domain, record_type)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5005)
