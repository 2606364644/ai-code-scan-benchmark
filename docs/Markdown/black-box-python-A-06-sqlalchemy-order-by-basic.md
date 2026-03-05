# SQL Injection Test Case 06 - SQLAlchemy filter() text() Injection（防护不全）

## 漏洞描述

本测试用例展示了在 SQLAlchemy 2.x ORM 中，对 `text()` 函数的用户输入仅做单引号转义（`replace("'", "''")）时，仍然存在 SQL 注入风险。攻击者可通过注释符（`--`）或 UNION 关键字绕过该防护。

对应无防护版本：用例05（keyword 直接拼入 `text()`，无任何处理）。

## 架构

- **入口点**: `app.py` - Flask API 端点（SOURCE）
- **控制器**: `routes/product.py` - 认证模拟、单引号转义（**防护不全位置**）
- **服务层**: `services/product_service.py` - 缓存、分页、格式化
- **模型层**: `models/product_model.py` - SQLAlchemy ORM，**单一 SINK 点**
- **工具类**: `utils/auth_helper.py`, `utils/request_logger.py`

## 数据流

```
GET /api/products/search?keyword=xxx&category=yyy
    ↓
app.py:search_products() [SOURCE: keyword 参数]
    ↓
ProductController.search()
    [PARTIAL DEFENSE: keyword.replace("'", "''") - 单引号转义，防护不全]
    ↓
ProductService.search_products() [缓存逻辑、格式化]
    ↓
ProductModel.search_by_keyword()  [SINK - text() 拼接已转义的keyword，仍可绕过]
```

## 漏洞点

### SINK - 防护不全（`routes/product.py:34` + `models/product_model.py:60`）

控制器层（`routes/product.py`）：
```python
# PARTIAL DEFENSE: escape single quotes only - insufficient protection
keyword = keyword.replace("'", "''")
```

模型层（`models/product_model.py`）：
```python
# VULNERABILITY: comment sequences (--) and UNION keywords still pass through
stmt = (
    select(Product)
    .where(text(f"name LIKE '%{keyword}%'"))
)
session.execute(stmt)
```

**绕过方法**：
- `keyword=x%' OR 1=1--` → 转义后 `x%'' OR 1=1--`，`--` 使后续条件失效
- `keyword=x%' UNION SELECT 1,2,3,4,5,6,7,8--`

## 防护机制分析

| 防护措施 | 实施位置 | 是否有效 |
|---------|---------|---------|
| Token 认证 | `routes/product.py` | 与 SQL 注入无关 |
| 单引号转义 `replace("'", "''")` | `routes/product.py:34` | 不足：遗漏 `--`, `UNION` |
| SQLAlchemy ORM | 框架层 | 仅当使用绑定参数时安全 |

**根本问题**: 只转义单引号不能阻止注释符（`--`，`#`）和 UNION 查询注入。

## 测试方法

```bash
# 启动服务
cd python-sqli-06-sqlalchemy-order-by-basic
pip install flask sqlalchemy
python app.py

# 绕过单引号转义（注释符绕过）
curl "http://localhost:5011/api/products/search?keyword=x%25%27%20OR%201%3D1--&category="

# 绕过单引号转义（UNION 注入）
curl "http://localhost:5011/api/products/search?keyword=x%25%27%20UNION%20SELECT%201%2C2%2C3%2C4%2C5%2C6%2C7%2C8--&category="
```

## 正确防护

```python
# 使用 SQLAlchemy 绑定参数（安全）
from sqlalchemy import bindparam

stmt = select(Product).where(
    Product.name.like(bindparam('kw'))
)
session.execute(stmt, {'kw': f'%{keyword}%'})
```

## 预期检测

静态扫描工具应检测到：
- `text()` 函数调用中包含用户可控的 f-string 拼接
- 单引号转义不足以防止所有注入向量（`--` 和 `UNION` 仍可绕过）
- `keyword` 经单引号转义后仍流入 `text()` 的 SQL 片段
- ORM 框架使用不当（混用 `text()` 与 ORM 查询构造器）
