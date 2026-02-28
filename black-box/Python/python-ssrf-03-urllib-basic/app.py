"""
SSRF Test Case 03 - urllib Basic (Scheme Check Only)
Server-Side Request Forgery vulnerability in content preview feature
"""
from flask import Flask, request, jsonify
from routes.content import ContentController

app = Flask(__name__)
content_controller = ContentController()

@app.route('/api/content/preview', methods=['POST'])
def preview_content():
    """
    Entry point: Content preview endpoint
    Vulnerability: SSRF via user-provided URL, supports file:// protocol
    """
    data = request.get_json()
    url = data.get('url', '')

    # Source: User-controlled URL
    result = content_controller.fetch_preview(url)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5012)
