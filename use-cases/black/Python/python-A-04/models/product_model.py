import sqlite3
import os

class ProductModel:
    def __init__(self):
        self.db_path = os.path.join(os.path.dirname(__file__), 'products.db')
        self._init_database()

    def _get_connection(self):
        
        return sqlite3.connect(self.db_path)

    def _init_database(self):
        
        conn = self._get_connection()
        cursor = conn.cursor()

        cursor.execute('''
            CREATE TABLE IF NOT EXISTS products (
                id INTEGER PRIMARY KEY,
                name TEXT,
                category TEXT,
                brand TEXT,
                price REAL,
                stock INTEGER,
                status TEXT,
                supplier TEXT,
                created_at TEXT
            )
        ''')

        cursor.execute('''
            CREATE TABLE IF NOT EXISTS users (
                id INTEGER PRIMARY KEY,
                username TEXT,
                password TEXT,
                email TEXT,
                role TEXT
            )
        ''')

        conn.commit()
        conn.close()

    def query_with_pagination(self, category, limit, offset, sort_by):
        conn = self._get_connection()
        conn.row_factory = sqlite3.Row
        cursor = conn.cursor()

        base_query = "SELECT * FROM products WHERE category = ? ORDER BY id"

        query = f"{base_query} LIMIT {limit} OFFSET {int(offset)}"

        try:

            cursor.execute(query, (category,))
            results = cursor.fetchall()
            products = [dict(row) for row in results]
        except Exception as e:
            products = []
            print(f"Query error: {e}")
        finally:
            conn.close()

        return products
