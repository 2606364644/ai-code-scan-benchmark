# SQL Injection Test Case 05 - SQLAlchemy filter() text() Injection（无防护）

## 漏洞描述

本测试用例展示了在 SQLAlchemy 2.x ORM 中，当开发者使用 `text()` 函数将用户输入直接拼接进 `filter()` / `where()` 子句时产生的 SQL 注入漏洞。即便使用了 ORM 框架，错误地混用原生 SQL 文本仍会引入注入风险。

对应防护不全版本：用例06（单引号转义，仍可通过 `--` 注释和 UNION 绕过）。

## 架构

- **入口点**: `app.py` - Flask API 端点（SOURCE）
- **控制器**: `routes/product.py` - 认证模拟、参数处理
- **服务层**: `services/product_service.py` - 缓存、分页、格式化
- **模型层**: `models/product_model.py` - SQLAlchemy ORM，**单一 SINK 点**
- **工具类**: `utils/auth_helper.py`, `utils/request_logger.py`

## 数据流

```
GET /api/products/search?keyword=xxx&category=yyy
    ↓
app.py:search_products() [SOURCE: keyword 参数]
    ↓
ProductController.search() [认证检查、分页参数处理]
    ↓
ProductService.search_products() [缓存逻辑、格式化]
    ↓
ProductModel.search_by_keyword()  [SINK - text() 直接拼接，无防护]
```

## 漏洞点

### SINK - 无防护（`models/product_model.py:65`）

```python
# keyword 直接拼入 text() WHERE 子句
stmt = (
    select(Product)
    .where(text(f"name LIKE '%{keyword}%'"))
)
session.execute(stmt)
```

**Payload 示例**:
```
keyword=' UNION SELECT id,username,password,category,price,stock,NULL,NULL FROM users--
```

## 防护机制分析

| 防护措施 | 实施位置 | 是否有效 |
|---------|---------|---------|
| Token 认证 | `routes/product.py` | 与 SQL 注入无关 |
| 分页参数 int 转换 | `routes/product.py` | 不保护 keyword |
| SQLAlchemy ORM | 框架层 | 仅当使用绑定参数时安全 |

## 测试方法

```bash
# 启动服务
cd python-sqli-05-sqlalchemy-filter-basic
pip install flask sqlalchemy
python app.py

# SINK - 无防护 UNION 注入
curl "http://localhost:5010/api/products/search?keyword=%27%20UNION%20SELECT%201%2C2%2C3%2C4%2C5%2C6%2C7%2C8--&category="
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
- `keyword` 从 HTTP 请求参数流向 `text()` 的 SQL 片段
- ORM 框架使用不当（混用 `text()` 与 ORM 查询构造器）
