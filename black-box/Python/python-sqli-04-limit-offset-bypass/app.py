"""
Flask application entry point
SOURCE: Receives untrusted user input from HTTP requests
"""
from flask import Flask, request, jsonify
from routes.product import ProductController

app = Flask(__name__)
product_controller = ProductController()

@app.route('/api/products', methods=['GET'])
def list_products():
    """
    SOURCE: Product listing with pagination
    LIMIT and OFFSET from query parameters
    """
    category = request.args.get('category', '')
    limit = request.args.get('limit', '20')  # User controlled
    offset = request.args.get('offset', '0')  # User controlled
    sort_by = request.args.get('sort', 'id')

    result = product_controller.get_product_list(category, limit, offset, sort_by)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, port=5003)
