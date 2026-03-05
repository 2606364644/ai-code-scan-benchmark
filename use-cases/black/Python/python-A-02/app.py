from flask import Flask, request, jsonify
from routes.report import ReportController

app = Flask(__name__)
report_controller = ReportController()

@app.route('/api/reports/generate', methods=['POST'])
def generate_report():
    data = request.get_json()
    table_name = data.get('table_name', 'sales')
    sort_field = data.get('sort_by', 'date')
    filters = data.get('filters', {})

    result = report_controller.generate_dynamic_report(
        table_name, sort_field, filters
    )
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5001)
