# SQL Injection Test Case 08 - SQLAlchemy order_by() Dynamic Sort Injection（防护不全）

## 漏洞描述

本测试用例展示了在 SQLAlchemy 2.x 中，`ORDER BY` 子句无法使用参数化绑定，当控制器仅对 `sort_field` 做正则验证而忽略 `sort_dir` 时，攻击者可通过 `sort_dir` 参数注入任意 SQL。

对应无防护版本：用例07（sort_field 和 sort_dir 均无验证）。

## 架构

- **入口点**: `app.py` - Flask API 端点（SOURCE）
- **控制器**: `routes/report.py` - RBAC 检查、sort_field 正则验证（**防护不全位置**）
- **服务层**: `services/report_service.py` - 报表聚合、格式化
- **模型层**: `models/employee_model.py` - SQLAlchemy ORM，**单一 SINK 点**
- **工具类**: `utils/auth_helper.py`, `utils/audit_logger.py`

## 数据流

```
GET /api/reports/employees?sort_field=salary&sort_dir=DESC
    ↓
app.py:get_employee_report() [SOURCE: sort_field, sort_dir 参数]
    ↓
ReportController.get_employee_report()
    [PARTIAL DEFENSE: sort_field 正则验证 ^[a-zA-Z_][a-zA-Z0-9_]*$，sort_dir 未验证]
    ↓
ReportService.build_employee_report() [报表聚合]
    ↓
EmployeeModel.fetch_employees() [SINK: order_by(text(f"{sort_field} {sort_dir}"))]
```

## 漏洞点

### SINK - 防护不全（`routes/report.py:35-37` + `models/employee_model.py:61`）

控制器层（`routes/report.py`）：
```python
# PARTIAL DEFENSE: validate sort_field format (alphanumeric + underscore)
# but sort_dir is NOT validated - still user-controlled
if not re.match(r'^[a-zA-Z_][a-zA-Z0-9_]*$', sort_field):
    sort_field = 'id'
# sort_dir 直接透传到模型层
```

模型层（`models/employee_model.py`）：
```python
# VULNERABILITY: sort_field is regex-validated but sort_dir is still user-controlled
stmt = stmt.order_by(text(f"{sort_field} {sort_dir}"))
```

**绕过方法**（通过 sort_dir 注入）:
```
sort_dir=ASC,(SELECT name FROM sqlite_master WHERE type='table' LIMIT 1)--
sort_dir=ASC; DROP TABLE employees--
```

## 防护机制分析

| 防护措施 | 实施位置 | 覆盖的参数 | 是否有效 |
|---------|---------|----------|---------|
| 正则验证 `^[a-zA-Z_][a-zA-Z0-9_]*$` | `routes/report.py:35` | sort_field | 对 sort_field 有效 |
| RBAC 角色检查 | `routes/report.py:22` | 不保护 SQL | 与注入无关 |
| sort_dir 验证 | 无 | sort_dir | 不存在 |
| 参数化绑定 | 未使用于 ORDER BY | - | 无法保护列名/方向 |

**根本问题**: `sort_dir` 未做白名单限制，`ORDER BY` 子句无法参数化，即使使用 SQLAlchemy ORM 也仍需手动防护排序子句。

## 测试方法

```bash
# 启动服务
cd python-sqli-08-sqlalchemy-bulk-insert-raw
pip install flask sqlalchemy
python app.py

# 绕过 sort_field 验证，通过 sort_dir 注入
curl -H "Authorization: Bearer report-viewer" \
  "http://localhost:5013/api/reports/employees?sort_field=salary&sort_dir=ASC%2C%28SELECT+name+FROM+sqlite_master+WHERE+type%3D%27table%27+LIMIT+1%29--"

# sort_dir DROP 注入
curl -H "Authorization: Bearer report-viewer" \
  "http://localhost:5013/api/reports/employees?sort_field=salary&sort_dir=ASC%3B+DROP+TABLE+employees--"
```

## 正确防护

```python
# 使用白名单验证两个参数
ALLOWED_FIELDS = {'id', 'name', 'salary', 'department', 'hire_date'}
ALLOWED_DIRS = {'ASC', 'DESC'}

if sort_field not in ALLOWED_FIELDS:
    sort_field = 'id'
if sort_dir.upper() not in ALLOWED_DIRS:
    sort_dir = 'ASC'
```

## 预期检测

静态扫描工具应检测到：
- `order_by(text())` 中包含用户可控变量
- `sort_dir` 从 HTTP 请求直达 `text()` 拼接，无验证
- `sort_field` 的正则验证未覆盖 `sort_dir`（防护不完整）
- `ORDER BY` 子句的字符串拼接模式
