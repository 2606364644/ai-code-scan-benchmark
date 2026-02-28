"""
Report Model - Database access layer using SQLAlchemy
SINK: SQL Injection in table names, ORDER BY, and column names
"""
import sqlite3
import os
from sqlalchemy import create_engine, text
from sqlalchemy.orm import sessionmaker

class ReportModel:
    def __init__(self):
        self.db_path = os.path.join(os.path.dirname(__file__), 'reports.db')
        self.engine = create_engine(f'sqlite:///{self.db_path}')
        Session = sessionmaker(bind=self.engine)
        self.session = Session()
        self._init_database()

    def _init_database(self):
        """Initialize database with sample tables"""
        conn = sqlite3.connect(self.db_path)
        cursor = conn.cursor()

        cursor.execute('''
            CREATE TABLE IF NOT EXISTS sales (
                id INTEGER PRIMARY KEY,
                product TEXT,
                amount REAL,
                date TEXT,
                region TEXT
            )
        ''')

        cursor.execute('''
            CREATE TABLE IF NOT EXISTS orders (
                id INTEGER PRIMARY KEY,
                customer_id INTEGER,
                total REAL,
                status TEXT,
                created_at TEXT
            )
        ''')

        conn.commit()
        conn.close()

    def query_dynamic_table(self, table_name, sort_field, where_clause, params):
        """
        SINK: SQL Injection via table name and ORDER BY
        Even though using ORM, dynamic table names can't be parameterized
        """
        # VULNERABILITY: Table name and ORDER BY can't be parameterized in SQL
        # Even with ORM, these must be string interpolation
        query = text(f"""
            SELECT * FROM {table_name}
            WHERE {where_clause}
            ORDER BY {sort_field}
        """)

        try:
            # Parameters only apply to WHERE clause
            result = self.session.execute(query, params)
            rows = result.fetchall()
            return rows
        except Exception as e:
            print(f"Query error: {e}")
            return []

    def __del__(self):
        """Cleanup"""
        if hasattr(self, 'session'):
            self.session.close()
