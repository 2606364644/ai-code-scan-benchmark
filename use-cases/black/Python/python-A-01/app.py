from flask import Flask, request, jsonify
from routes.user import UserController

app = Flask(__name__)
user_controller = UserController()

@app.route('/api/users/search', methods=['GET'])
def search_users():
    username = request.args.get('username', '')
    department = request.args.get('department', '')

    result = user_controller.search_users(username, department)
    return jsonify(result)

@app.route('/health', methods=['GET'])
def health_check():
    return jsonify({"status": })

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5000)
