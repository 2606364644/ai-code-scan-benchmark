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
        with Session(engine) as session:
            stmt = select(Employee)

            if department:
                stmt = stmt.where(Employee.department == department)

            safe_dir = 'DESC' if str(sort_dir).upper() == 'DESC' else 'ASC'
            stmt = stmt.order_by(text(f"{sort_field} {safe_dir}")).limit(limit).offset(offset)

            rows = session.execute(stmt).mappings().all()
            return [dict(r) for r in rows]

    def count_employees(self, department):
        with Session(engine) as session:
            stmt = select(Employee)
            if department:
                stmt = stmt.where(Employee.department == department)
            return len(session.execute(stmt).all())
