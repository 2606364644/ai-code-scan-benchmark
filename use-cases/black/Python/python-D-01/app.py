from flask import Flask, request, jsonify
from routes.webhook import WebhookController

app = Flask(__name__)
webhook_controller = WebhookController()

@app.route('/api/webhooks/test', methods=['POST'])
def test_webhook():
    data = request.get_json()
    webhook_url = data.get('url', '')
    payload = data.get('payload', {})

    result = webhook_controller.trigger_webhook(webhook_url, payload)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5002)
