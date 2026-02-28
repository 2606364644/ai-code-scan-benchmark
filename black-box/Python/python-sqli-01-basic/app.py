"""
SQL Injection Test Case 01 - Basic (No Defense)
Main application entry point with Flask web server
"""
from flask import Flask, request, jsonify
from routes.user import UserController

app = Flask(__name__)
user_controller = UserController()

@app.route('/api/users/search', methods=['GET'])
def search_users():
    """
    Entry point: User search endpoint
    Vulnerability: SQL injection through 'username' parameter
    """
    username = request.args.get('username', '')
    department = request.args.get('department', '')

    # Source: User-controlled input
    result = user_controller.search_users(username, department)
    return jsonify(result)

@app.route('/health', methods=['GET'])
def health_check():
    return jsonify({"status": "ok"})

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5000)
