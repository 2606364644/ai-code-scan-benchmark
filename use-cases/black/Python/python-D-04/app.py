from flask import Flask, request, jsonify
from routes.feed import FeedController

app = Flask(__name__)
feed_controller = FeedController()

@app.route('/api/feeds/subscribe', methods=['POST'])
def subscribe_feed():
    data = request.get_json()
    feed_url = data.get('feed_url', '')

    result = feed_controller.subscribe(feed_url)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5013)
