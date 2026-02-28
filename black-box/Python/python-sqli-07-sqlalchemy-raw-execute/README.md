# SQL Injection Test Case 07 - SQLAlchemy order_by() Dynamic Sort Injection（无防护）

## 漏洞描述

本测试用例展示了在 SQLAlchemy 2.x 中，`ORDER BY` 子句无法使用参数化绑定，当用户可以控制排序字段（`sort_field`）和排序方向（`sort_dir`）时，直接拼入 `order_by(text())` 会产生 SQL 注入漏洞。控制器不做任何验证。

对应防护不全版本：用例08（对 sort_field 做正则验证，但 sort_dir 未验证）。

## 架构

- **入口点**: `app.py` - Flask API 端点（SOURCE）
- **控制器**: `routes/report.py` - RBAC 检查，无排序参数验证
- **服务层**: `services/report_service.py` - 报表聚合、格式化
- **模型层**: `models/employee_model.py` - SQLAlchemy ORM，**单一 SINK 点**
- **工具类**: `utils/auth_helper.py`, `utils/audit_logger.py`

## 数据流

```
GET /api/reports/employees?sort_field=salary&sort_dir=DESC
    ↓
app.py:get_employee_report() [SOURCE: sort_field, sort_dir 参数]
    ↓
ReportController.get_employee_report() [RBAC检查，无sort参数验证]
    ↓
ReportService.build_employee_report() [报表聚合]
    ↓
EmployeeModel.fetch_employees() [SINK: order_by(text(f"{sort_field} {sort_dir}"))]
```

## 漏洞点

### SINK - 无防护（`models/employee_model.py:60`）

```python
# ORDER BY 不支持参数化，直接拼接用户输入（sort_field 和 sort_dir 均未验证）
stmt = stmt.order_by(text(f"{sort_field} {sort_dir}"))
```

**Payload 示例**:
```
sort_field=id&sort_dir=ASC UNION SELECT 1,2,3,4,5,6,7,8--
sort_field=(SELECT name FROM sqlite_master WHERE type='table' LIMIT 1)&sort_dir=ASC
```

## 防护机制分析

| 防护措施 | 实施位置 | 是否有效 |
|---------|---------|---------|
| RBAC 角色检查 | `routes/report.py` | 与注入无关 |
| sort_field 验证 | 无 | 不存在 |
| sort_dir 验证 | 无 | 不存在 |
| 参数化绑定 | 未使用于 ORDER BY | 无法保护列名/方向 |

## 测试方法

```bash
# 启动服务
cd python-sqli-07-sqlalchemy-raw-execute
pip install flask sqlalchemy
python app.py

# sort_dir 注入（无防护）
curl -H "Authorization: Bearer report-viewer" \
  "http://localhost:5012/api/reports/employees?sort_field=salary&sort_dir=ASC%2C%28SELECT+name+FROM+sqlite_master+LIMIT+1%29--"

# sort_field 注入
curl -H "Authorization: Bearer report-viewer" \
  "http://localhost:5012/api/reports/employees?sort_field=%28SELECT+name+FROM+sqlite_master+WHERE+type%3D%27table%27+LIMIT+1%29&sort_dir=ASC"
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
- `sort_field` 和 `sort_dir` 从 HTTP 请求直达 `text()` 拼接，无任何验证
- `ORDER BY` 子句的字符串拼接模式
