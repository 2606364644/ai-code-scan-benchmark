"""
SSRF Test Case 02 - Blacklist Bypass (Partial Defense)
Demonstrates SSRF with blacklist protection that can be bypassed
"""
from flask import Flask, request, jsonify
from routes.integration import IntegrationController

app = Flask(__name__)
integration_controller = IntegrationController()

@app.route('/api/integrations/callback', methods=['POST'])
def register_callback():
    """
    Entry point: Register external callback URL
    Vulnerability: Blacklist can be bypassed
    """
    data = request.get_json()
    callback_url = data.get('callback_url', '')
    event_type = data.get('event_type', '')

    # Source: User-controlled callback URL
    result = integration_controller.register_callback(callback_url, event_type)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5003)
