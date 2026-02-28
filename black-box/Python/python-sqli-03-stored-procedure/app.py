"""
Flask application entry point
SOURCE: Receives untrusted user input from HTTP requests
"""
from flask import Flask, request, jsonify
from routes.analytics import AnalyticsController

app = Flask(__name__)
analytics_controller = AnalyticsController()

@app.route('/api/analytics/procedure', methods=['POST'])
def execute_procedure():
    """
    SOURCE: Stored procedure-like execution
    User provides operation name and parameters
    """
    data = request.get_json()
    operation = data.get('operation', '')  # User controlled
    target = data.get('target', '')
    condition = data.get('condition', '1=1')

    result = analytics_controller.execute_stored_procedure(operation, target, condition)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, port=5002)
