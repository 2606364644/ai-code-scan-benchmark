import sqlite3
import os

class UserModel:
    def __init__(self):
        self.db_path = os.path.join(os.path.dirname(__file__), 'database.db')
        self._init_database()

    def _get_connection(self):
        
        return sqlite3.connect(self.db_path)

    def _init_database(self):
        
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
        conn = self._get_connection()
        conn.row_factory = sqlite3.Row
        cursor = conn.cursor()

        query = "SELECT id, username, email, department, role FROM users WHERE 1=1"
        params = []

        if username:

            query += f" AND username LIKE '{username}'"

        if department:

            query += " AND department = ?"
            params.append(department)

        try:
            cursor.execute(query, params)
            results = cursor.fetchall()
            users = [dict(row) for row in results]
        except Exception as e:
            users = []
            print(f"Database error: {e}")
        finally:
            conn.close()

        return users
