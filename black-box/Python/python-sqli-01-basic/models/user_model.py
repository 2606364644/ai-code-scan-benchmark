"""
User Model - Data access layer
SINK: Executes SQL queries with unsanitized user input
"""
import sqlite3
import os

class UserModel:
    def __init__(self):
        self.db_path = os.path.join(os.path.dirname(__file__), 'database.db')
        self._init_database()

    def _get_connection(self):
        """Get database connection"""
        return sqlite3.connect(self.db_path)

    def _init_database(self):
        """Initialize database with sample data"""
        conn = self._get_connection()
        cursor = conn.cursor()

        cursor.execute('''
            CREATE TABLE IF NOT EXISTS users (
                id INTEGER PRIMARY KEY,
                username TEXT,
                email TEXT,
                department TEXT,
                role TEXT,
                password TEXT
            )
        ''')

        cursor.execute('''
            CREATE TABLE IF NOT EXISTS user_activities (
                id INTEGER PRIMARY KEY,
                user_id INTEGER,
                activity TEXT,
                timestamp TEXT
            )
        ''')

        conn.commit()
        conn.close()

    def search_users(self, username, department):
        """
        SINK: SQL Injection vulnerability
        Concatenates user input directly into SQL query
        """
        conn = self._get_connection()
        conn.row_factory = sqlite3.Row
        cursor = conn.cursor()

        # Vulnerable: Direct string concatenation in SQL query
        query = "SELECT id, username, email, department, role FROM users WHERE 1=1"

        if username:
            # VULNERABILITY: User input concatenated directly
            query += f" AND username LIKE '{username}'"

        if department:
            # VULNERABILITY: User input concatenated directly
            query += f" AND department = '{department}'"

        try:
            cursor.execute(query)
            results = cursor.fetchall()
            users = [dict(row) for row in results]
        except Exception as e:
            users = []
            print(f"Database error: {e}")
        finally:
            conn.close()

        return users
