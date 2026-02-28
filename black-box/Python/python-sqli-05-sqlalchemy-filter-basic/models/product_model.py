"""
Product Model - Data access layer using SQLAlchemy 2.x
SINK: Uses text() to build filter conditions, allowing SQL injection

Single SINK:
  search_by_keyword  - SINK: no protection, direct f-string into text()
"""
import os
from sqlalchemy import create_engine, Column, Integer, String, Float, text, select, func
from sqlalchemy.orm import DeclarativeBase, Session

DB_PATH = os.path.join(os.path.dirname(__file__), 'products.db')
engine = create_engine(f'sqlite:///{DB_PATH}', echo=False)


class Base(DeclarativeBase):
    pass


class Product(Base):
    __tablename__ = 'products'

    id = Column(Integer, primary_key=True)
    name = Column(String(200))
    category = Column(String(100))
    price = Column(Float)
    stock = Column(Integer)
    status = Column(String(50))
    brand = Column(String(100))
    supplier = Column(String(100))


def _init_db():
    Base.metadata.create_all(engine)
    with Session(engine) as session:
        existing = session.execute(select(Product).limit(1)).first()
        if existing:
            return
        sample_data = [
            Product(name='Laptop Pro 15', category='electronics', price=1299.99, stock=50, status='active', brand='TechBrand', supplier='SupplierA'),
            Product(name='Wireless Mouse', category='electronics', price=29.99, stock=200, status='active', brand='ClickCo', supplier='SupplierB'),
            Product(name='Office Chair', category='furniture', price=399.99, stock=30, status='active', brand='ComfortPlus', supplier='SupplierC'),
            Product(name='Standing Desk', category='furniture', price=799.99, stock=15, status='active', brand='DeskWorks', supplier='SupplierC'),
            Product(name='Notebook A5', category='stationery', price=4.99, stock=1000, status='active', brand='PaperCo', supplier='SupplierD'),
        ]
        session.add_all(sample_data)
        session.commit()


_init_db()


class ProductModel:

    def search_by_keyword(self, keyword, category, limit, offset):
        """
        SINK 1 (无防护): keyword 直接通过 f-string 拼入 text() WHERE 子句
        攻击者可注入任意 SQL，例如：
          keyword = "' UNION SELECT id,username,password,email,NULL,NULL,NULL,NULL FROM users--"
        """
        with Session(engine) as session:
            # VULNERABILITY: keyword is user-controlled, directly embedded in SQL text
            stmt = (
                select(Product)
                .where(text(f"name LIKE '%{keyword}%'"))
                .where(Product.category == category if category else text('1=1'))
                .limit(limit)
                .offset(offset)
            )
            rows = session.execute(stmt).mappings().all()
            return [dict(r) for r in rows]

    def count_by_keyword(self, keyword, category):
        """安全的计数查询，使用 ORM 参数化，无 SQL 注入风险"""
        with Session(engine) as session:
            stmt = select(func.count()).select_from(Product).where(
                Product.name.like(f'%{keyword}%')
            )
            if category:
                stmt = stmt.where(Product.category == category)
            return session.execute(stmt).scalar() or 0
