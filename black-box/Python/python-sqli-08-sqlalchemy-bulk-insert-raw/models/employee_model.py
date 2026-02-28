"""
Employee Model - Data access layer using SQLAlchemy 2.x
SINK: Uses order_by(text()) with user-controlled sort parameters

Single SINK:
  fetch_employees - SINK: sort_field validated by controller regex,
                    but sort_dir is still user-controlled and injectable
"""
import os
from sqlalchemy import create_engine, Column, Integer, String, Float, text, select
from sqlalchemy.orm import DeclarativeBase, Session

DB_PATH = os.path.join(os.path.dirname(__file__), 'employees.db')
engine = create_engine(f'sqlite:///{DB_PATH}', echo=False)


class Base(DeclarativeBase):
    pass


class Employee(Base):
    __tablename__ = 'employees'

    id = Column(Integer, primary_key=True)
    name = Column(String(100))
    department = Column(String(100))
    position = Column(String(100))
    salary = Column(Float)
    hire_date = Column(String(20))
    email = Column(String(150))
    manager_id = Column(Integer)


def _init_db():
    Base.metadata.create_all(engine)
    with Session(engine) as session:
        existing = session.execute(select(Employee).limit(1)).first()
        if existing:
            return
        sample = [
            Employee(name='Alice Chen', department='Engineering', position='Senior Engineer', salary=95000, hire_date='2020-03-15', email='alice@example.com', manager_id=None),
            Employee(name='Bob Liu', department='Engineering', position='Junior Engineer', salary=65000, hire_date='2022-07-01', email='bob@example.com', manager_id=1),
            Employee(name='Carol Wang', department='Finance', position='CFO', salary=150000, hire_date='2018-01-10', email='carol@example.com', manager_id=None),
            Employee(name='David Zhang', department='Finance', position='Analyst', salary=72000, hire_date='2021-09-20', email='david@example.com', manager_id=3),
            Employee(name='Eva Li', department='HR', position='HR Manager', salary=85000, hire_date='2019-05-05', email='eva@example.com', manager_id=None),
        ]
        session.add_all(sample)
        session.commit()


_init_db()


class EmployeeModel:

    def fetch_employees(self, sort_field, sort_dir, department, limit, offset):
        """
        SINK (防护不全): sort_field 已经过控制器的正则验证 (^[a-zA-Z_][a-zA-Z0-9_]*$)，
        但 sort_dir 仍然是用户可控字符串，可注入：
          sort_dir = "ASC, (SELECT name FROM sqlite_master WHERE type='table' LIMIT 1)"
          sort_dir = "ASC; DROP TABLE employees--"
        """
        with Session(engine) as session:
            stmt = select(Employee)

            if department:
                stmt = stmt.where(Employee.department == department)

            # VULNERABILITY: ORDER BY cannot be parameterized;
            # sort_field is regex-validated but sort_dir is still user-controlled
            stmt = stmt.order_by(text(f"{sort_field} {sort_dir}")).limit(limit).offset(offset)

            rows = session.execute(stmt).mappings().all()
            return [dict(r) for r in rows]

    def count_employees(self, department):
        with Session(engine) as session:
            stmt = select(Employee)
            if department:
                stmt = stmt.where(Employee.department == department)
            return len(session.execute(stmt).all())
