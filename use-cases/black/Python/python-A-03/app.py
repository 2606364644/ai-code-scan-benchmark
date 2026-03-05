from flask import Flask, request, jsonify
from routes.analytics import AnalyticsController

app = Flask(__name__)
analytics_controller = AnalyticsController()

@app.route('/api/analytics/procedure', methods=['POST'])
def execute_procedure():
    data = request.get_json()
    operation = data.get('operation', '')
    target = data.get('target', '')
    condition = data.get('condition', '1=1')

    result = analytics_controller.execute_stored_procedure(operation, target, condition)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, port=5002)
