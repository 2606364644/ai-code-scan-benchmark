"""
Flask application entry point
SOURCE: Receives untrusted user input from HTTP requests
"""
from flask import Flask, request, jsonify
from routes.product import ProductController

app = Flask(__name__)
product_controller = ProductController()


@app.route('/api/products/search', methods=['GET'])
def search_products():
    """
    SOURCE: Product search endpoint
    keyword and category from query parameters - user controlled
    """
    keyword = request.args.get('keyword', '')
    category = request.args.get('category', '')
    page = request.args.get('page', '1')
    page_size = request.args.get('page_size', '10')

    result = product_controller.search(keyword, category, page, page_size)
    return jsonify(result)


if __name__ == '__main__':
    app.run(debug=True, port=5010)
