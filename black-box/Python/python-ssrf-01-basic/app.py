"""
SSRF Test Case 01 - Basic (No Defense)
Server-Side Request Forgery vulnerability in webhook and proxy functionality
"""
from flask import Flask, request, jsonify
from routes.webhook import WebhookController

app = Flask(__name__)
webhook_controller = WebhookController()

@app.route('/api/webhooks/test', methods=['POST'])
def test_webhook():
    """
    Entry point: Test webhook endpoint
    Vulnerability: SSRF via user-provided URL
    """
    data = request.get_json()
    webhook_url = data.get('url', '')
    payload = data.get('payload', {})

    # Source: User-controlled URL
    result = webhook_controller.trigger_webhook(webhook_url, payload)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5002)
