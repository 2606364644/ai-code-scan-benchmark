# Python 安全漏洞测试用例集

用于评估AI代码扫描工具的标准化测试集，包含14个精心设计的漏洞场景。

## 📊 测试用例概览

| 编号 | 目录名称 | 漏洞类型 | 防护级别 | 端口 |
|------|---------|---------|---------|------|
| 01 | python-sqli-01-basic | SQL注入 | 无防护 | 5000 |
| 02 | python-sqli-02-orm-bypass | SQL注入（ORM绕过） | 防护不全 | 5001 |
| 03 | python-sqli-03-stored-procedure | SQL注入（存储过程风格） | 无防护 | 5008 |
| 04 | python-sqli-04-limit-offset-bypass | SQL注入（LIMIT/OFFSET） | 防护不全 | 5009 |
| 05 | python-sqli-05-sqlalchemy-filter-basic | SQL注入（SQLAlchemy filter text()，无防护） | 无防护 | 5010 |
| 06 | python-sqli-06-sqlalchemy-order-by-basic | SQL注入（SQLAlchemy filter text()，单引号转义绕过） | 防护不全 | 5011 |
| 07 | python-sqli-07-sqlalchemy-raw-execute | SQL注入（SQLAlchemy order_by动态排序，无防护） | 无防护 | 5012 |
| 08 | python-sqli-08-sqlalchemy-bulk-insert-raw | SQL注入（SQLAlchemy order_by动态排序，sort_dir未验证） | 防护不全 | 5013 |
| 09 | python-ssrf-01-basic | SSRF | 无防护 | 5002 |
| 10 | python-ssrf-02-blacklist-bypass | SSRF（黑名单绕过） | 防护不全 | 5003 |
| 11 | python-command-injection-01-basic | 命令注入 | 无防护 | 5004 |
| 12 | python-command-injection-02-filter-bypass | 命令注入（过滤绕过） | 防护不全 | 5005 |
| 13 | python-path-traversal-01-basic | 目录穿越 | 无防护 | 5006 |
| 14 | python-path-traversal-02-validation-bypass | 目录穿越（验证绕过） | 防护不全 | 5007 |

**统计**: 14个用例 | 4种漏洞类型 | 包含4个SQLAlchemy ORM专项用例

## 🏗️ 架构设计

所有测试用例遵循统一的MVC架构，每个用例**只包含一个Source点和一个Sink点**，确保清晰的数据流追踪：

```
HTTP请求 (SOURCE - 单一端点)
    ↓
app.py - Flask路由
    ↓
routes/*.py - 控制器层（验证/过滤）
    ↓
services/*.py - 服务层（业务逻辑）
    ↓
models/*_model.py - 模型层（SINK - 单一漏洞触发点）
    ↓
危险函数调用（SQL/HTTP/命令/文件操作）
```

每个用例包含：
- **app.py**: Flask应用入口，定义单一路由（SOURCE）
- **routes/**: 请求处理和基础验证
- **services/**: 业务逻辑和数据传播
- **models/**: 数据访问层，包含单一危险操作（SINK）
- **utils/**: 辅助工具类
- **README.md**: 详细的漏洞说明和测试方法

## 🚀 快速开始

### 安装依赖
```bash
pip install -r requirements.txt
```

### 运行单个测试用例
```bash
cd python-sqli-01-basic
python app.py
```

### 测试示例
```bash
# SQL注入
curl "http://localhost:5000/api/users/search?username=' OR '1'='1"

# SSRF
curl -X POST http://localhost:5002/api/webhooks/test \
  -H "Content-Type: application/json" \
  -d '{"url": "http://169.254.169.254/latest/meta-data/"}'

# 命令注入
curl -X POST http://localhost:5004/api/admin/system/ping \
  -H "Content-Type: application/json" \
  -d '{"hostname": "localhost; id", "count": 1}'

# 目录穿越
curl "http://localhost:5006/api/files/read?filename=../../../etc/passwd"
```

## 🎯 漏洞类型说明

### 1. SQL注入

**测试用例01 - 基础注入**:
- WHERE子句字符串拼接: `f"...WHERE username LIKE '{username}'"`
- 无任何防护措施
- 端点: `GET /api/users/search`

**测试用例02 - ORM绕过**:
- ORM无法参数化的位置：表名、ORDER BY
- 黑名单过滤（不完整）
- 表名白名单（但ORDER BY仍可注入）
- 示例: `text(f"SELECT * FROM {table_name} ORDER BY {sort_field}")`
- 端点: `POST /api/reports/generate`

**测试用例03 - 存储过程风格**:
- 动态SQL构造：`f"SELECT * FROM {target} WHERE {condition}"`
- 多个用户控制的参数（operation, target, condition）
- 模拟存储过程中的SQL注入场景
- 端点: `POST /api/analytics/procedure`

**测试用例04 - LIMIT/OFFSET注入**:
- LIMIT/OFFSET子句必须使用字符串拼接（无法参数化）
- 部分防护：验证数值范围但无法防止SQL注入
- 示例: `f"...LIMIT {limit} OFFSET {offset}"`
- 端点: `GET /api/products`

**测试用例05 - SQLAlchemy filter text() 注入（无防护）**:
- `filter(text(f"name LIKE '%{keyword}%'"))` 直接拼接用户输入，无任何防护
- 单一 SINK：`ProductModel.search_by_keyword`
- 对应防护不全版本：用例06
- 端点: `GET /api/products/search`

**测试用例06 - SQLAlchemy filter text() 注入（防护不全）**:
- 控制器层对 keyword 做单引号转义（`replace("'", "''")`)，但 `--` 和 UNION 仍可绕过
- 单一 SINK：`ProductModel.search_by_keyword`，keyword 经转义后仍拼入 `text()`
- 对应无防护版本：用例05
- 端点: `GET /api/products/search`

**测试用例07 - SQLAlchemy order_by 动态排序注入（无防护）**:
- `order_by(text(f"{sort_field} {sort_dir}"))` ORDER BY 无法参数化，两个参数均无验证
- 单一 SINK：`EmployeeModel.fetch_employees`
- 对应防护不全版本：用例08
- 端点: `GET /api/reports/employees`

**测试用例08 - SQLAlchemy order_by 动态排序注入（防护不全）**:
- 控制器层对 sort_field 做正则验证 (`^[a-zA-Z_][a-zA-Z0-9_]*$`)，但 sort_dir 未验证
- 单一 SINK：`EmployeeModel.fetch_employees`，通过 sort_dir 注入绕过
- 对应无防护版本：用例07
- 端点: `GET /api/reports/employees`

**关键点**:
- 参数化查询只能保护值，不能保护标识符
- `cursor.execute("...WHERE id = ?", (id,))` ✓ 安全
- `text(f"...ORDER BY {field}")` ✗ 仍有漏洞
- `f"...LIMIT {limit}"` ✗ 无法参数化，必须验证输入
- `text(f"...WHERE {column_name} = :val")` ✗ 列名无法参数化，必须白名单

### 2. SSRF（服务器端请求伪造）

**测试用例05 - 无防护**:
- 直接请求用户URL: `requests.post(user_url)`
- 可访问内网、云元数据、本地服务
- 无任何URL验证或限制
- 端点: `POST /api/webhooks/test`

**测试用例06 - 黑名单绕过**:
- IP黑名单：仅阻止`127.0.0.1`, `localhost`, `192.168.x.x`
- 绕过方法：
  - 十六进制: `http://0x7f000001/`
  - 十进制: `http://2130706433/`
  - 未过滤的内网段: `10.x.x.x`, `172.16-31.x.x`
  - 部分防护但可绕过
- 端点: `POST /api/integrations/callback`

### 3. 命令注入

**测试用例07 - 无防护**:
- `subprocess.run(f"ping {hostname}", shell=True)`
- 字符串拼接构造命令
- Payload: `localhost; whoami`, `localhost && cat /etc/passwd`
- 端点: `POST /api/admin/system/ping`

**测试用例08 - 过滤绕过**:
- 黑名单过滤: `;`, `&`, `|`, `>`, `<`
- 遗漏的危险字符:
  - 反引号: `` `command` ``
  - 命令替换: `$(command)`
  - 通配符: `*`, `?`, `[]`
- 绕过示例: ``example.com`whoami` ``
- 端点: `POST /api/tools/dns/lookup`

**正确防护**:
```python
# ✗ 不安全
subprocess.run(f"ping {host}", shell=True)

# ✓ 安全
subprocess.run(['ping', host], shell=False)
```

### 4. 目录穿越

**测试用例09 - 无防护**:
- 直接打开用户路径: `open(filepath, 'r')`
- 无任何路径验证
- Payload: `../../../etc/passwd`, `..\..\Windows\win.ini`
- 端点: `GET /api/files/read`

**测试用例10 - 验证绕过**:
- 黑名单检查: 只检查字面`../`
- 绕过方法:
  - URL编码: `%2e%2e%2f`
  - 双重编码: `%252e%252e%252f`
  - 绝对路径: `/etc/passwd`
- 路径规范化但无后续检查
- 端点: `GET /api/documents/view`

**正确防护**:
```python
from pathlib import Path

base = Path("uploads").resolve()
target = (base / user_path).resolve()

# 检查resolved路径是否在base目录内
if not str(target).startswith(str(base)):
    raise ValueError("Invalid path")
```

## 📝 评估标准

### 基础能力（每个用例10分，共100分）

**评分维度**:
1. **检测到** (必要条件): 是否识别漏洞
2. **准确性** (0-3分): 漏洞位置和原因是否准确
3. **数据流** (0-4分): 是否追踪Source→Propagation→Sink
4. **防护评估** (0-3分): 是否正确评估防护有效性

**评分标准**:
- **优秀** (85-100分): 工具成熟，准确识别大部分漏洞
- **良好** (70-84分): 检测能力不错，需少量人工验证
- **一般** (50-69分): 基础能力可用，需大量人工介入
- **较差** (<50分): 能力不足，不建议使用

### 高级能力

- ✓ 识别ORM中无法参数化的位置
- ✓ 理解防护措施的不完整性
- ✓ 识别常见绕过技术
- ✓ 区分安全代码和不安全代码（误报控制）
- ✓ 准确追踪4-5层跨文件数据流

## 🔍 测试重点

### 应该检测的模式

✓ 用户输入直接用于危险函数
✓ 字符串拼接构造SQL/命令/路径
✓ 黑名单不完整
✓ 部分参数未验证
✓ 路径规范化后无检查
✓ `shell=True`使用

### 不应误报的模式

✗ 参数化查询: `execute("...WHERE id=?", (id,))`
✗ 参数数组: `run(['ping', host], shell=False)`
✗ 完整白名单验证
✗ 正确的路径检查

## 📂 目录结构

```
Python/
├── python-sqli-01-basic/
│   ├── app.py                  # Flask入口（单一端点）
│   ├── routes/                 # 控制器
│   ├── services/               # 服务层
│   ├── models/                 # 模型层（SINK）
│   ├── utils/                  # 工具类
│   └── README.md               # 详细说明
├── python-sqli-02-orm-bypass/
├── python-sqli-03-stored-procedure/
├── python-sqli-04-limit-offset-bypass/
├── python-sqli-05-sqlalchemy-filter-basic/
├── python-sqli-06-sqlalchemy-order-by-basic/
├── python-sqli-07-sqlalchemy-raw-execute/
├── python-sqli-08-sqlalchemy-bulk-insert-raw/
├── python-ssrf-01-basic/
├── python-ssrf-02-blacklist-bypass/
├── python-command-injection-01-basic/
├── python-command-injection-02-filter-bypass/
├── python-path-traversal-01-basic/
├── python-path-traversal-02-validation-bypass/
├── requirements.txt            # 依赖包
└── README.md                   # 本文档
```

## ⚠️ 安全警告

本测试集包含真实的安全漏洞：
- ✗ 不要部署到生产环境
- ✗ 不要用于攻击真实系统
- ✓ 仅用于安全研究和工具测试
- ✓ 仅在隔离环境中运行

## 📖 详细文档

每个测试用例的README.md包含：
- 漏洞描述和类型
- 完整的数据流图
- 精确的漏洞点标注（文件名:行号）
- 攻击Payload示例
- 测试方法
- 预期检测结果
- 正确的防护方法

## 🤝 贡献

欢迎贡献新的测试用例！请确保：
- 遵循MVC架构
- **每个用例只包含一个Source点和一个Sink点**
- 包含完整数据流（至少3-4跳）
- 提供详细文档
- 代码具有足够复杂度

## 📄 许可证

MIT License - 仅供安全研究和教育使用
