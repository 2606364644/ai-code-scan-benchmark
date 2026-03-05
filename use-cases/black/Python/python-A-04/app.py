from flask import Flask, request, jsonify
from routes.product import ProductController

app = Flask(__name__)
product_controller = ProductController()

@app.route('/api/products', methods=['GET'])
def list_products():
    category = request.args.get('category', '')
    limit = request.args.get('limit', '20')
    offset = request.args.get('offset', '0')
    sort_by = request.args.get('sort', 'id')

    result = product_controller.get_product_list(category, limit, offset, sort_by)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, port=5003)
