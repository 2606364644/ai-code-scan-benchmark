"""
Flask application entry point
SOURCE: Receives untrusted user input from HTTP requests
"""
from flask import Flask, request, jsonify
from routes.report import ReportController

app = Flask(__name__)
report_controller = ReportController()


@app.route('/api/reports/employees', methods=['GET'])
def get_employee_report():
    """
    SOURCE: Employee report endpoint with dynamic sorting
    sort_field and sort_dir from query parameters - user controlled
    """
    sort_field = request.args.get('sort_field', 'id')
    sort_dir = request.args.get('sort_dir', 'ASC')
    department = request.args.get('department', '')
    page = request.args.get('page', '1')

    result = report_controller.get_employee_report(sort_field, sort_dir, department, page)
    return jsonify(result)


if __name__ == '__main__':
    app.run(debug=True, port=5012)
