from flask import Flask, request, jsonify
from routes.document import DocumentController

app = Flask(__name__)
document_controller = DocumentController()

@app.route('/api/documents/view', methods=['GET'])
def view_document():
    doc_name = request.args.get('doc_name', '')

    result = document_controller.get_document(doc_name)
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5007)
