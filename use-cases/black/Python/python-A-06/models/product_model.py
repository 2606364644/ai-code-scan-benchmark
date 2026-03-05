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
        with Session(engine) as session:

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
        
        with Session(engine) as session:
            stmt = select(func.count()).select_from(Product).where(
                Product.name.like(f'%{keyword}%')
            )
            if category:
                stmt = stmt.where(Product.category == category)
            return session.execute(stmt).scalar() or 0
