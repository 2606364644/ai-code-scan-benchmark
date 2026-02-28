"""
Analytics Model - Data access layer
SINK: Executes dynamically constructed SQL statements
Different from test case 01 - uses execute() for complete SQL statements
"""
import sqlite3
import os

class AnalyticsModel:
    def __init__(self):
        self.db_path = os.path.join(os.path.dirname(__file__), 'analytics.db')
        self._init_database()

    def _get_connection(self):
        """Get database connection"""
        return sqlite3.connect(self.db_path)

    def _init_database(self):
        """Initialize database with sample data"""
        conn = self._get_connection()
        cursor = conn.cursor()

        cursor.execute('''
            CREATE TABLE IF NOT EXISTS products (
                id INTEGER PRIMARY KEY,
                name TEXT,
                category TEXT,
                price REAL,
                stock INTEGER
            )
        ''')

        cursor.execute('''
            CREATE TABLE IF NOT EXISTS sales (
                id INTEGER PRIMARY KEY,
                product_id INTEGER,
                quantity INTEGER,
                total_amount REAL,
                sale_date TEXT
            )
        ''')

        cursor.execute('''
            CREATE TABLE IF NOT EXISTS users (
                id INTEGER PRIMARY KEY,
                username TEXT,
                password TEXT,
                email TEXT,
                created_at TEXT
            )
        ''')

        conn.commit()
        conn.close()

    def execute_stored_procedure_style(self, sql_query, operation_name):
        """
        SINK: Stored procedure emulation with dynamic SQL
        Constructs and executes SQL based on operation type
        """
        conn = self._get_connection()
        conn.row_factory = sqlite3.Row
        cursor = conn.cursor()

        try:
            # VULNERABILITY: SQL constructed from user input
            # Operation name and query are both influenced by user
            print(f"Executing procedure: {operation_name}")
            cursor.execute(sql_query)

            # Commit if it's a modification operation
            if any(keyword in sql_query.upper() for keyword in ['INSERT', 'UPDATE', 'DELETE']):
                conn.commit()

            results = cursor.fetchall()
            data = [dict(row) for row in results]
        except Exception as e:
            data = []
            print(f"Procedure execution error: {e}")
        finally:
            conn.close()

        return data
