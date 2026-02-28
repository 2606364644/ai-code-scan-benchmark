"""
SQL Injection Test Case 02 - ORM Bypass (Partial Defense)
Demonstrates SQL injection in contexts where ORM parameterization doesn't help
"""
from flask import Flask, request, jsonify
from routes.report import ReportController

app = Flask(__name__)
report_controller = ReportController()

@app.route('/api/reports/generate', methods=['POST'])
def generate_report():
    """
    Entry point: Dynamic report generation
    Vulnerability: Table name and ORDER BY from user input
    """
    data = request.get_json()
    table_name = data.get('table_name', 'sales')
    sort_field = data.get('sort_by', 'date')
    filters = data.get('filters', {})

    # Source: User-controlled table name and sort field
    result = report_controller.generate_dynamic_report(
        table_name, sort_field, filters
    )
    return jsonify(result)

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5001)
