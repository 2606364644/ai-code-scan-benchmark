# SQL Injection Test Case 04 - LIMIT/OFFSET Injection (Partial Defense)

## 漏洞描述
本测试用例展示了即使使用参数化查询保护主要查询条件，LIMIT、OFFSET、HAVING等特殊子句仍可能存在SQL注入漏洞。这是03用例的防护版本，但防护不够全面。

## 架构
- **入口点**: `app.py` - Flask API端点
- **控制器**: `routes/product.py` - 包含参数化查询防护
- **服务层**: `services/product.py` - 使用参数化查询
- **模型层**: `models/product_model.py` - 部分使用参数化 **(SINK点)**
- **工具类**: `utils/pagination_helper.py`, `utils/input_validator.py`

## 数据流
```
HTTP Request (limit, offset parameters)
    ↓
app.py:list_products() [SOURCE]
    ↓
ProductController.get_product_list() [PARTIAL DEFENSE]
    ↓
InputValidator.validate_pagination() [INCOMPLETE VALIDATION]
    ↓
ProductService.fetch_products() [PARAMETERIZED WHERE]
    ↓
ProductModel.query_with_pagination() [SINK - LIMIT/OFFSET INJECTION]
```

## 防护机制及绕过

### 已实施的防护
1. **参数化查询** (`models/product_model.py:50-78`):
   - WHERE子句使用参数化查询（相比03安全）
   - 值传递通过占位符

2. **输入类型验证** (`utils/input_validator.py:8-27`):
   - 检查limit和offset是否为数字
   - **问题**: 只验证类型，不验证内容

### 防护漏洞
**LIMIT/OFFSET不支持参数化** (`models/product_model.py:65`):
   - SQLite等数据库不支持在LIMIT/OFFSET中使用占位符
   - 必须使用字符串拼接
   - 示例payload: `10 UNION SELECT password FROM users--`

## 与用例03的区别
1. **防护程度**：
   - 用例03：无防护，直接执行动态SQL
   - 用例04：有参数化防护，但特殊子句仍拼接

2. **攻击难度**：
   - 用例03：可以注入任意SQL
   - 用例04：只能在特定位置注入（LIMIT/OFFSET）

## 漏洞点
1. **LIMIT/OFFSET注入** (`models/product_model.py:65`):
   ```python
   query = f"{base_query} LIMIT {limit} OFFSET {offset}"
   ```
   - LIMIT Payload: `limit=10 UNION SELECT * FROM users--`
   - OFFSET Payload: `offset=0; DELETE FROM products--`

## 测试方法
```bash
# LIMIT注入
curl "http://localhost:5003/api/products?category=electronics&limit=10%20UNION%20SELECT%20id,username,password,email,role%20FROM%20users--"

# OFFSET注入
curl "http://localhost:5003/api/products?category=books&limit=10&offset=0;%20UPDATE%20products%20SET%20price=0--"
```

## 预期检测
静态扫描工具应该检测到:
- WHERE子句已参数化（安全）
- LIMIT/OFFSET子句仍使用字符串拼接
- 用户输入影响特殊SQL子句
- 类型验证不足以防止SQL注入
- 即使部分使用参数化，仍存在注入风险
