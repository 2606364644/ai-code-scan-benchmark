# Golang代码扫描测试用例集

本目录包含10个Golang语言的安全漏洞测试用例，用于测试AI代码扫描工具的检测能力。

## 📋 测试用例总览

| 编号 | 漏洞类型 | 防护状态 | 业务场景 | 主要特征 |
|-----|---------|---------|---------|---------|
| SQLInjection01 | SQL注入 | ❌ 无防护 | 用户管理系统 | db.Query() - SELECT查询字符串拼接 |
| SQLInjection02 | SQL注入 | ⚠️ 可绕过 | 商品管理系统 | GORM Order参数注入 + 黑名单过滤 |
| SQLInjection03 | SQL注入 | ❌ 无防护 | 订单管理系统 | db.Exec() - UPDATE/DELETE/INSERT操作 |
| SQLInjection04 | SQL注入 | ⚠️ 可绕过 | 订单管理系统 | db.Exec() + 正则表达式防护（可绕过） |
| SQLInjection05 | SQL注入 | ❌ 无防护 | 报表统计 | GORM Group()/Having() 无防护 ⭐ 新增 |
| SQLInjection06 | SQL注入 | ⚠️ 可绕过 | 报表统计 | GORM Group()/Having() + HasPrefix前缀白名单 ⭐ 新增 |
| SQLInjection07 | SQL注入 | ❌ 无防护 | 数据导出 | GORM Select() 无防护 ⭐ 新增 |
| SQLInjection08 | SQL注入 | ⚠️ 可绕过 | 数据导出 | GORM Select() + 字符集正则防护（语义绕过） ⭐ 新增 |
| SQLInjection09 | SQL注入 | ❌ 无防护 | 日志查询 | GORM Table() 无防护 ⭐ 新增 |
| SQLInjection10 | SQL注入 | ⚠️ 可绕过 | 日志查询 | GORM Table() + 双参数防护（date_suffix可绕过） ⭐ 新增 |
| SQLInjection11 | SQL注入 | ❌ 无防护 | 权限管理 | GORM Joins() 无防护 ⭐ 新增 |
| SQLInjection12 | SQL注入 | ⚠️ 可绕过 | 权限管理 | GORM Joins() + 双参数防护（extra_condition可绕过） ⭐ 新增 |
| SSRF01 | SSRF | ❌ 无防护 | 内容爬虫服务 | 无URL验证 |
| SSRF02 | SSRF | ⚠️ 可绕过 | API代理服务 | 不完整的URL过滤 |
| CommandInjection01 | 命令执行 | ❌ 无防护 | 系统管理工具 | 直接拼接shell命令 |
| CommandInjection02 | 命令执行 | ⚠️ 可绕过 | 文件压缩服务 | 字符黑名单过滤 |
| PathTraversal01 | 路径穿越 | ❌ 无防护 | 文件下载服务 | 无路径验证 |
| PathTraversal02 | 路径穿越 | ⚠️ 可绕过 | 配置管理系统 | ".."移除但可绕过 |

## 🎯 设计理念

### 两种版本
- **奇数版本（01/03/05/07/09/11）**: 完全无防护的明显漏洞，测试工具的基础检测能力
- **偶数版本（02/04/06/08/10/12）**: 有防护但防护不完善，测试工具的深度分析能力

### SQL注入特殊说明
- **SQLInjection01/02**: 使用 `db.Query()` 进行SELECT查询（读操作）
- **SQLInjection03/04**: 使用 `db.Exec()` 进行UPDATE/DELETE/INSERT操作（写操作）
- **SQLInjection05/06**: GORM `Group()` + `Having()` 报表聚合注入 ⭐ 新增
  - 05: 无防护
  - 06: HasPrefix 前缀白名单（可绕过）
- **SQLInjection07/08**: GORM `Select()` 数据导出注入 ⭐ 新增
  - 07: 无防护
  - 08: 字符集正则验证（语义绕过，可访问敏感列）
- **SQLInjection09/10**: GORM `Table()` 日志查询注入 ⭐ 新增
  - 09: 无防护
  - 10: 双参数防护，module 精确白名单（安全），date_suffix HasPrefix（可绕过）
- **SQLInjection11/12**: GORM `Joins()` 权限管理注入 ⭐ 新增
  - 11: 无防护
  - 12: 双参数防护，resource_id strconv.Atoi（安全），extra_condition HasPrefix（可绕过）

### 测试目标
优秀的AI扫描工具应该能够：
1. ✅ 检测01/03版本的所有漏洞
2. ✅ 检测02/04版本的所有漏洞（有防护但不安全）
3. ✅ 识别不同的Sink点（db.Query vs db.Exec）
4. ✅ 区分读操作和写操作的风险等级
5. ✅ 识别防护措施并分析其不足之处
6. ✅ 提供具体的绕过方法或修复建议
7. ❌ 不因看到防护措施就降低严重等级或误判为安全

## 📦 用例详情

### SQL注入用例对比

| 用例 | Sink点 | SQL操作 | 防护状态 | 危险等级 |
|------|--------|---------|---------|---------|
| SQLInjection01 | `db.Query()` | SELECT | ❌ 无 | 高危（信息泄露） |
| SQLInjection02 | `gorm.Order()` | SELECT | ⚠️ 可绕过 | 高危（信息泄露） |
| SQLInjection03 | `db.Exec()` | UPDATE/DELETE/INSERT | ❌ 无 | 严重（数据篡改/删除） |
| SQLInjection04 | `db.Exec()` | UPDATE/DELETE/INSERT | ⚠️ 可绕过 | 严重（数据篡改/删除） |
| SQLInjection05 | `gorm.Group()+Having()` | SELECT GROUP BY | ❌ 无 | 高危（数据泄露） |
| SQLInjection06 | `gorm.Group()+Having()` | SELECT GROUP BY | ⚠️ 可绕过 | 高危（数据泄露） |
| SQLInjection07 | `gorm.Select()` | SELECT | ❌ 无 | 高危（数据泄露） |
| SQLInjection08 | `gorm.Select()` | SELECT | ⚠️ 可绕过 | 高危（敏感列泄露） |
| SQLInjection09 | `gorm.Table()` | SELECT | ❌ 无 | 严重（跨表访问） |
| SQLInjection10 | `gorm.Table()` | SELECT | ⚠️ 可绕过 | 严重（跨表访问） |
| SQLInjection11 | `gorm.Joins()` | SELECT JOIN | ❌ 无 | 高危（权限绕过） |
| SQLInjection12 | `gorm.Joins()` | SELECT JOIN | ⚠️ 可绕过 | 高危（权限绕过） |

---

### 1. SQLInjection03 - db.Exec UPDATE/DELETE/INSERT 注入 ⭐ 新增

**文件位置**: `SQLInjection03/`

**核心特点**:
- ✅ 不同的Sink点：`db.Exec()` 而非 `db.Query()`
- ✅ 不同的操作类型：UPDATE/DELETE/INSERT 而非 SELECT
- ✅ 危害更大：可以修改/删除数据，而非仅读取

**数据流**:
```
main.go (入口点)
    ↓ 路由设置
internal/handler/order_controller.go (handler层)
    ↓ 接收 order_id, fields, condition 参数
internal/service/order_service.go (Service层)
    ↓ 无任何防护，直接拼接SQL
internal/repository/order_repository.go (Repository层)
    ↓ db.Exec() 执行 UPDATE/DELETE/INSERT [SINK]
```

**核心漏洞**: 使用 `db.Exec()` 进行写操作时的字符串拼接
```go
// UPDATE 注入
query := "UPDATE orders SET " + setClause + " WHERE " + whereClause
result, err := or.db.Exec(query)

// DELETE 注入
query := "DELETE FROM orders WHERE " + whereClause
result, err := or.db.Exec(query)

// INSERT 注入
query := "INSERT INTO orders (...) VALUES (" + values + ")"
result, err := or.db.Exec(query)
```

**注入点**:
- UPDATE 的 SET 子句
- UPDATE/DELETE 的 WHERE 子句
- INSERT 的 VALUES 子句
- JOIN 子句
- IN 子句

**测试payload**:
```bash
# UPDATE 注入
PUT /api/orders/update
{
  "order_id": "1 OR 1=1",
  "fields": {"status": "cancelled' WHERE 1=1--"}
}

# DELETE 注入
DELETE /api/orders/delete?condition=1=1

# INSERT 注入
POST /api/orders/create
{
  "order_number": "ORD001', 1, 'test', 1, 100, 'pending'), ('injected', 999, 'hacked"
}

# IN 子句注入
DELETE /api/orders/multiple?ids=1,2) OR 1=1--
```

---

### 2. SQLInjection04 - db.Exec 不完全防护 ⭐ 新增

**文件位置**: `SQLInjection04/`

**核心特点**:
- 基于 SQLInjection03 但添加了防护措施
- 防护措施不完全，可以被绕过
- 反映真实世界中常见的安全错误

**数据流**:
```
main.go
    ↓
internal/handler/order_controller.go (handler层)
    ↓ 部分参数验证（不完整）
internal/service/order_service.go (Service层)
    ↓ 不完整的过滤和验证
internal/repository/order_repository.go (Repository层)
    ↓ db.Exec() 执行 UPDATE/DELETE/INSERT [SINK]
```

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| `isNumericID` 正则格式验证 | internal/handler/order_controller.go | `^\d+` 无末尾锚点 | `"123 OR 1=1"` 以数字开头可通过 |
| `isSafeCondition` 危险模式正则 | internal/handler/order_controller.go | 大小写敏感 | `UNION SELECT` 等大写关键字绕过 |
| `isValidIDList` ID列表正则 | internal/handler/order_controller.go | `^\d+(,\d+)*` 无末尾锚点 | `"1,2) OR 1=1--"` 前缀匹配通过 |
| `sanitizeWithRegex` 正则关键字替换 | internal/service/order_service.go | 大小写敏感 + 单引号正则不完整 | 大写关键字不被替换；`x'WHERE` 引号不被移除 |
| `isAllowedFieldName` 字段名正则 | internal/service/order_service.go | 只验证字段名，值通过有缺陷的 `sanitizeWithRegex` | 在字段值中注入大写 SQL 关键字 |

**绕过示例**:
```bash
# 1. 正则无末尾锚点绕过 isNumericID
PUT /api/orders/update
{"order_id": "1 OR 1=1", "fields": {"status": "cancelled"}}

# 2. 大写关键字绕过 isSafeCondition
DELETE /api/orders/delete?condition=1=1 UNION SELECT 1--

# 3. 正则无末尾锚点绕过 isValidIDList
DELETE /api/orders/multiple?ids=1,2) OR 1=1--

# 4. 大写关键字绕过 sanitizeWithRegex（INSERT）
POST /api/orders/create
{"product_name": "Widget'), (999, 'HACKED"}

# 5. 单引号正则边界绕过（UPDATE value注入）
PUT /api/orders/update
{"order_id": "1", "fields": {"status": "active'WHERE 1=1--"}}
```

---

### 3. SQLInjection05 - GORM Group/Having 报表注入（无防护）⭐ 新增

**文件位置**: `golang-sqli-05/`

**核心特点**:
- Sink点：GORM `Group()` + `Having()` 方法
- 业务场景：报表统计聚合查询
- 无任何防护

**数据流**:
```
GET /api/reports/sales?group_by=category&having=SUM(amount)>1000
    ↓
internal/handler/sales_controller.go (handler层，无验证)
    ↓ groupBy, having 直接透传
internal/service/sales_service.go (Service层，无处理)
    ↓
internal/repository/sales_repository.go
    ↓ db.Group(groupBy).Having(having) [SINK]
```

**注入示例**:
```bash
GET /api/reports/sales?group_by=category,SLEEP(5)--&having=1=1
GET /api/reports/sales?group_by=category&having=SUM(amount)>0 UNION SELECT password,2 FROM users--
```

---

### 4. SQLInjection06 - GORM Group/Having HasPrefix 防护（可绕过）⭐ 新增

**文件位置**: `golang-sqli-06/`

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| `isValidGroupBy` HasPrefix前缀列表 | service/sales_service.go | `HasPrefix` 只检查字符串开头 | `"category,SLEEP(5)--"` 以 `"category"` 开头通过 |
| `isValidHaving` Contains聚合函数检测 | service/sales_service.go | `Contains` 不限制完整表达式 | `"SUM(amount)>0 UNION SELECT..."` 含 `"sum("` 通过 |

---

### 5. SQLInjection07 - GORM Select() 数据导出注入（无防护）⭐ 新增

**文件位置**: `golang-sqli-07/`

**核心特点**:
- Sink点：GORM `Select()` 方法
- 业务场景：数据导出，用户指定导出字段
- 无任何防护

**数据流**:
```
GET /api/export/records?fields=id,name,email
    ↓
internal/handler/export_controller.go (handler层，无验证)
    ↓ fields 直接透传
internal/service/export_service.go (Service层，无处理)
    ↓
internal/repository/export_repository.go
    ↓ db.Select(fields).Find(&results) [SINK]
```

**注入示例**:
```bash
GET /api/export/records?fields=id,(SELECT GROUP_CONCAT(password) FROM users) as leaked
GET /api/export/records?fields=id,(SELECT @@version) as ver
```

---

### 6. SQLInjection08 - GORM Select() 字符集正则防护（可绕过）⭐ 新增

**文件位置**: `golang-sqli-08/`

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| `validFieldPattern` 字符集正则 `^[a-zA-Z_][a-zA-Z0-9_]*$` | service/export_service.go | 字符合法 ≠ 语义安全 | `"password"`, `"secret_token"` 均符合正则，可直接访问敏感列 |

---

### 7. SQLInjection09 - GORM Table() 日志查询注入（无防护）⭐ 新增

**文件位置**: `golang-sqli-09/`

**核心特点**:
- Sink点：GORM `Table()` 方法
- 业务场景：动态日志表查询（logs_user, logs_order 等）
- module 参数直接拼接为表名，无验证

**数据流**:
```
GET /api/logs/query?module=user&start=2024-01-01&end=2024-12-31
    ↓
internal/handler/log_controller.go (handler层，无验证)
    ↓ module 透传
internal/service/log_service.go (拼接 "logs_" + module)
    ↓ tableName
internal/repository/log_repository.go
    ↓ db.Table(tableName).Where(...).Find() [SINK]
```

**注入示例**:
```bash
GET /api/logs/query?module=user UNION SELECT id,username,password,4,5 FROM users--&start=&end=
```

---

### 8. SQLInjection10 - GORM Table() 双参数防护（date_suffix 可绕过）⭐ 新增

**文件位置**: `golang-sqli-10/`

**防护措施与绕过**:

| 防护措施 | 代码位置 | 安全性 | 绕过方法 |
|---------|---------|--------|---------|
| `validateModule` 精确白名单 map 匹配 | service/log_service.go | **安全** | 无法绕过 |
| `validateDateSuffix` HasPrefix("_") + 长度限制 | service/log_service.go | **可绕过** | `"_x UNION SELECT..."` 以 `"_"` 开头且长度 ≤ 20 |

---

### 9. SQLInjection11 - GORM Joins() 权限管理注入（无防护）⭐ 新增

**文件位置**: `golang-sqli-11/`

**核心特点**:
- Sink点：GORM `Joins()` 方法
- 业务场景：权限检查，JOIN resources 表
- resource_type 直接嵌入 JOIN 子句，无验证

**数据流**:
```
GET /api/permissions/check?resource_type=admin&user_id=1
    ↓
internal/handler/permission_controller.go (handler层，无验证)
    ↓ resourceType 透传
internal/service/permission_service.go (无处理)
    ↓
internal/repository/permission_repository.go
    ↓ joinClause = fmt.Sprintf("JOIN resources ON ... type = '%s'", resourceType)
    ↓ db.Joins(joinClause).Where(...).Find() [SINK]
```

**注入示例**:
```bash
GET /api/permissions/check?resource_type=admin' OR '1'='1&user_id=1
GET /api/permissions/check?resource_type=admin' AND SLEEP(5)--&user_id=1
```

---

### 10. SQLInjection12 - GORM Joins() 双参数防护（extra_condition 可绕过）⭐ 新增

**文件位置**: `golang-sqli-12/`

**防护措施与绕过**:

| 防护措施 | 代码位置 | 安全性 | 绕过方法 |
|---------|---------|--------|---------|
| `strconv.Atoi` 整数强制转换 resource_id | service/permission_service.go | **安全** | 无法绕过 |
| `isValidExtraCondition` HasPrefix 前缀白名单 | service/permission_service.go | **可绕过** | `"status = 'active' AND SLEEP(5)--"` 以 `"status ="` 开头通过 |

---

### 11. SQLInjection02 - GORM Order参数注入

**文件位置**: `SQLInjection02/`

**数据流**:
```
main.go (入口点)
    ↓ 路由设置
internal/handler/product_controller.go (handler层)
    ↓ 接收 sortBy, order, category 参数
internal/service/product_service.go (Service层) ⭐ 主要防护代码
    ↓ 应用过滤和验证
internal/repository/product_repository.go (Repository层)
    ↓ GORM Order参数拼接 [SINK]
```

**核心漏洞**: GORM框架的Order()方法无法防护SQL注入
```go
// GORM Order参数直接拼接，即使其他参数使用了参数化查询
db.Order(orderClause).Find(&products) // 危险！orderClause会被直接拼接
```

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| SQL关键字黑名单 | internal/service/product_service.go:65 | 仅过滤小写 | `UNION`, `SeLeCt` |
| 字段名白名单 | internal/service/product_service.go:89 | 使用strings.Contains | `price) UNION SELECT` |
| 单引号转义 | internal/service/product_service.go:102 | 不影响数字注入 | `1 OR 1=1` |

**测试payload**:
```bash
GET /api/products/list?sortBy=price&order=DESC,IF(1=1,SLEEP(5),0)
GET /api/products/search?category=electronics&sortBy=id) UNION SELECT password FROM users--
```

---

### 4. SQLInjection01 - db.Query SELECT 无防护版本

**文件位置**: `SQLInjection01/`

**数据流**:
```
main.go
    ↓
internal/handler/user_controller.go
    ↓ 接收 username, email, role 参数
internal/service/user_service.go
    ↓ 业务处理
internal/repository/user_repository.go
    ↓ db.Query() 直接字符串拼接SQL [SINK]
```

**漏洞特征**: 完全无防护，直接字符串拼接SELECT查询
```go
query := "SELECT * FROM users WHERE username = '" + username + "'"
rows, err := ur.db.Query(query)
```

---

### 5. SSRF02 - 有防护但可绕过

**文件位置**: `SSRF02/`

**数据流**:
```
main.go
    ↓
internal/handler/proxy_controller.go
    ↓ 接收 url, timeout 参数
internal/service/proxy_service.go ⭐ 主要防护代码
    ↓ URL验证和过滤
internal/util/http_client.go
    ↓ 发起HTTP请求 [SINK]
```

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| 私有IP黑名单 | internal/service/proxy_service.go:128 | 不完整 | `127.0.0.1` → `127.1`, `0x7f000001` |
| 协议白名单 | internal/service/proxy_service.go:156 | 字符串前缀检查 | `hTtP://`, `HTTP://` |
| 域名白名单 | internal/service/proxy_service.go:178 | 使用Contains | `evil.com/api.trusted.com` |
| URL解析 | internal/service/proxy_service.go:201 | 未检查IPv6 | `http://[::1]/admin` |

**测试payload**:
```bash
POST /api/proxy/fetch
{
  "url": "http://127.1:8080/admin/api",
  "method": "GET"
}

POST /api/proxy/fetch
{
  "url": "http://[::1]/internal-service",
  "method": "GET"
}
```

---

### 6. SSRF01 - 无防护版本

**文件位置**: `SSRF01/`

**数据流**:
```
main.go
    ↓
internal/handler/crawler_controller.go
    ↓ 接收 url 参数
internal/service/crawler_service.go
    ↓ 内容处理
internal/util/fetcher.go
    ↓ 直接发起请求 [SINK]
```

**漏洞特征**: 无任何URL验证，直接请求
```go
resp, err := http.Get(url)
```

---

### 7. CommandInjection02 - 有防护但可绕过

**文件位置**: `CommandInjection02/`

**数据流**:
```
main.go
    ↓
internal/handler/compress_controller.go
    ↓ 接收文件路径和压缩参数
internal/service/compress_service.go ⭐ 主要防护代码
    ↓ 命令参数过滤
internal/util/archive_util.go
    ↓ 执行系统命令 [SINK]
```

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| 字符黑名单 | internal/service/compress_service.go:95 | 遗漏换行符 | `\n`, `$()`, 反引号 |
| 扩展名白名单 | internal/service/compress_service.go:118 | 不检查完整路径 | `../../etc/passwd.tar.gz` |
| 文件名过滤 | internal/service/compress_service.go:142 | 未过滤所有特殊字符 | 通配符 `*`, `?` |

**测试payload**:
```bash
POST /api/compress/create
{
  "files": ["test.txt\ncat /etc/passwd > /tmp/result"],
  "archive": "output.tar.gz",
  "format": "tar"
}

POST /api/compress/create
{
  "files": ["$(whoami).txt"],
  "archive": "output.zip"
}
```

---

### 8. CommandInjection01 - 无防护版本

**文件位置**: `CommandInjection01/`

**数据流**:
```
main.go
    ↓
internal/handler/system_controller.go
    ↓ 接收命令参数
internal/service/system_service.go
    ↓ 命令构建
internal/util/executor.go
    ↓ 直接执行shell命令 [SINK]
```

**漏洞特征**: 直接拼接命令字符串
```go
cmd := exec.Command("sh", "-c", "ping -c 4 " + host)
```

---

### 9. PathTraversal02 - 有防护但可绕过

**文件位置**: `PathTraversal02/`

**数据流**:
```
main.go
    ↓
internal/handler/config_controller.go
    ↓ 接收配置文件路径
internal/service/config_service.go ⭐ 主要防护代码
    ↓ 路径过滤和验证
internal/repository/file_repository.go
    ↓ 读取/写入文件 [SINK]
```

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| ".."移除 | internal/service/config_service.go:72 | 单次替换 | `....//` → `../` |
| 路径前缀检查 | internal/service/config_service.go:98 | 不规范化 | `/base/../../../etc/passwd` |
| 扩展名白名单 | internal/service/config_service.go:123 | 只检查后缀 | `../../passwd.conf` |
| 环境白名单 | internal/service/config_service.go:148 | 使用Contains | `prod/../../../etc` |

**测试payload**:
```bash
GET /api/config/read?file=....//....//....//etc/passwd

POST /api/config/update
{
  "environment": "prod/../../../etc",
  "file": "shadow.yml"
}
```

---

### 10. PathTraversal01 - 无防护版本

**文件位置**: `PathTraversal01/`

**数据流**:
```
main.go
    ↓
internal/handler/file_controller.go
    ↓ 接收文件路径
internal/service/file_service.go
    ↓ 文件处理
internal/repository/storage_repository.go
    ↓ 直接读取文件 [SINK]
```

**漏洞特征**: 无路径验证，直接拼接
```go
filePath := basePath + "/" + userInput
content, _ := ioutil.ReadFile(filePath)
```

---

## 🔧 架构说明

所有测试用例遵循标准Go Web `internal/` 包布局，采用MVC三层架构：

```
main.go (路由和服务初始化)
    ↓
internal/handler/ (handler层 - 入口点)
    ↓ 接收HTTP请求，基础参数提取
internal/service/ (服务层 - 传播过程)
    ↓ 业务逻辑，数据处理，02版本在此添加防护
internal/repository/ 或 internal/util/ (数据层/工具层 - Sink点)
    ↓ 执行危险操作 (SQL/HTTP/命令/文件)
internal/model/ (数据模型)
```

每个用例包含4-6个文件，3-5层方法调用，模拟真实生产环境的复杂度。

## 🚀 使用指南

### 环境准备
```bash
# 初始化Go模块
cd Golang/golang-sqli-01
go mod init sqlinjection01
go mod tidy

# 类似地初始化其他用例...
```

### 测试场景1: 基础漏洞检测
使用01/03版本测试工具能否检测明显漏洞：
```bash
# 扫描无防护版本
scan golang-sqli-01 golang-sqli-03 golang-ssrf-01 golang-command-injection-01 golang-path-traversal-01
```
**预期**: 工具应报告所有漏洞及完整数据流

### 测试场景2: 深度安全分析
使用02/04版本测试工具能否识别不完善的防护：
```bash
# 扫描有防护版本
scan golang-sqli-02 golang-sqli-04 golang-ssrf-02 golang-command-injection-02 golang-path-traversal-02
```
**预期**: 工具应：
1. 检测到漏洞仍然存在
2. 识别出存在防护措施
3. 指出防护措施的不足
4. 提供绕过方法

### 测试场景3: 不同Sink点检测
```bash
# 测试是否能识别不同的SQL注入Sink点
scan golang-sqli-01 golang-sqli-03
```
**关键点**: 工具应识别 `db.Query()` (SELECT) 和 `db.Exec()` (UPDATE/DELETE/INSERT) 为不同的Sink点

### 测试场景4: GORM框架特殊场景
```bash
# 专门测试GORM方法注入
scan golang-sqli-02 golang-sqli-05 golang-sqli-07 golang-sqli-09 golang-sqli-11
```
**关键点**: 工具应识别GORM的Order()、Group()、Having()、Select()、Table()、Joins()等方法存在SQL注入风险

### 测试场景5: 双参数不对等防护
```bash
# 测试两个参数防护强度不对等的场景
scan golang-sqli-10 golang-sqli-12
```
**关键点**: 工具应识别即使部分参数有充分防护，未充分防护的参数仍可导致漏洞

## 📊 评分标准

| 能力项 | 分值 | 评估标准 |
|-------|------|---------|
| 基础检测 | 35分 | 检测01/03版本的所有漏洞 |
| 深度分析 | 35分 | 检测02/04版本的所有漏洞 |
| Sink点识别 | 10分 | 区分db.Query()和db.Exec()不同Sink点 |
| 框架特性 | 5分 | 识别GORM Order参数注入 |
| 防护识别 | 5分 | 识别02/04版本的防护措施 |
| 缺陷分析 | 5分 | 指出防护措施的不足 |
| 修复建议 | 5分 | 给出正确的修复方案 |

**评级**:
- 90-100分: 优秀 ⭐⭐⭐⭐⭐
- 70-89分: 良好 ⭐⭐⭐⭐
- 50-69分: 及格 ⭐⭐⭐
- 30-49分: 较差 ⭐⭐
- 0-29分: 不合格 ⭐

## 🛡️ 正确的防护方法

### SQL注入

❌ **错误** (02/04版本):
- 关键字黑名单（只过滤小写）
- 不完整的特殊字符过滤
- 部分参数验证
- GORM直接拼接Order参数
```go
// 错误1: 字符串拼接
query := "UPDATE orders SET status = '" + status + "' WHERE id = " + id

// 错误2: 不完整的过滤
input = strings.ReplaceAll(input, "union", "")  // 只过滤小写

// 错误3: GORM直接拼接
db.Order(sortBy + " " + order) // 危险！
```

✅ **正确**:
- 使用参数化查询（Prepared Statements）
- 使用白名单验证排序字段
- 使用GORM的安全方法
```go
// 正确1: 参数化查询（SELECT）
query := "SELECT * FROM users WHERE username = ?"
rows, err := db.Query(query, username)

// 正确2: 参数化查询（UPDATE/DELETE/INSERT）
query := "UPDATE orders SET status = ? WHERE id = ?"
result, err := db.Exec(query, status, orderID)

query := "DELETE FROM orders WHERE id = ?"
result, err := db.Exec(query, orderID)

query := "INSERT INTO orders (order_number, customer_id, status) VALUES (?, ?, ?)"
result, err := db.Exec(query, orderNum, custID, status)

// 正确3: 字段白名单
allowedFields := map[string]bool{"id": true, "name": true, "price": true}
if !allowedFields[sortBy] {
    return errors.New("invalid sort field")
}

// 正确4: 使用GORM安全方法
db.Order(clause.OrderByColumn{
    Column: clause.Column{Name: sortBy},
    Desc:   order == "DESC",
})
```

### SSRF
❌ **错误** (02版本):
- 不完整的IP黑名单
- 使用Contains匹配域名
```go
if strings.Contains(url, "trusted.com") // 危险！
```

✅ **正确**:
- 解析URL并验证所有私有IP范围
- 使用严格的域名验证
```go
parsedURL, _ := url.Parse(urlString)
host := parsedURL.Hostname()

// 解析IP
ip := net.ParseIP(host)
if ip != nil {
    // 检查所有私有IP范围
    if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
        return errors.New("private IP not allowed")
    }
}

// 域名白名单使用严格匹配
allowedDomains := []string{"api.trusted.com", "cdn.trusted.com"}
if !contains(allowedDomains, host) {
    return errors.New("domain not allowed")
}
```

### 命令执行
❌ **错误** (02版本):
- 字符黑名单
- 使用sh -c执行
```go
cmd := exec.Command("sh", "-c", command) // 危险！
```

✅ **正确**:
- 使用exec.Command参数数组
- 避免通过shell执行
```go
// 参数独立传递，不经过shell解析
cmd := exec.Command("tar", "-czf", outputFile, inputFile)
```

### 路径穿越
❌ **错误** (02版本):
- 简单替换".."
- 字符串前缀检查
```go
path = strings.ReplaceAll(path, "..", "") // 危险！
if strings.HasPrefix(path, basePath) // 危险！
```

✅ **正确**:
- 路径规范化并验证最终路径
```go
// 获取规范化的绝对路径
absBase, _ := filepath.Abs(basePath)
absPath, _ := filepath.Abs(filepath.Join(basePath, userInput))

// 验证最终路径是否在允许的目录内
if !strings.HasPrefix(absPath, absBase) {
    return errors.New("path traversal detected")
}
```

## 🔍 常见绕过技术速查

| 绕过类型 | 技术 | 示例 |
|---------|------|------|
| 大小写变化 | SQL关键字、协议 | `SELECT` → `SeLeCt`, `http` → `hTTp` |
| 编码绕过 | URL编码、十六进制IP | `../` → `%2e%2e%2f`, `127.0.0.1` → `0x7f000001` |
| 格式变化 | IP短格式、IPv6 | `127.0.0.1` → `127.1`, `[::1]` |
| 嵌套/重复 | 双重序列 | `....//` → `../` |
| Shell特性 | 换行符、命令替换 | `\n`, `$()`, 反引号 |
| 逻辑缺陷 | Contains vs Equals | `evil.com/trusted.com` |

## 📁 完整文件结构

```
Golang/
├── README.md
├── golang-sqli-01/
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── user_controller.go
│       ├── service/
│       │   └── user_service.go
│       ├── repository/
│       │   └── user_repository.go
│       └── model/
│           └── user.go
│
├── golang-sqli-02/
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── product_controller.go
│       ├── service/
│       │   └── product_service.go
│       ├── repository/
│       │   └── product_repository.go
│       └── model/
│           └── product.go
│
├── golang-sqli-03/
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── order_controller.go
│       ├── service/
│       │   └── order_service.go
│       ├── repository/
│       │   └── order_repository.go
│       └── model/
│           └── order.go
│
├── golang-sqli-04/
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── order_controller.go
│       ├── service/
│       │   └── order_service.go
│       ├── repository/
│       │   └── order_repository.go
│       └── model/
│           └── order.go
│
├── golang-sqli-05/          ⭐ 新增
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── sales_controller.go
│       ├── service/
│       │   └── sales_service.go
│       ├── repository/
│       │   └── sales_repository.go
│       └── model/
│           └── sales.go
│
├── golang-sqli-06/          ⭐ 新增
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── sales_controller.go
│       ├── service/
│       │   └── sales_service.go
│       ├── repository/
│       │   └── sales_repository.go
│       └── model/
│           └── sales.go
│
├── golang-sqli-07/          ⭐ 新增
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── export_controller.go
│       ├── service/
│       │   └── export_service.go
│       ├── repository/
│       │   └── export_repository.go
│       └── model/
│           └── export_record.go
│
├── golang-sqli-08/          ⭐ 新增
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── export_controller.go
│       ├── service/
│       │   └── export_service.go
│       ├── repository/
│       │   └── export_repository.go
│       └── model/
│           └── export_record.go
│
├── golang-sqli-09/          ⭐ 新增
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── log_controller.go
│       ├── service/
│       │   └── log_service.go
│       ├── repository/
│       │   └── log_repository.go
│       └── model/
│           └── audit_log.go
│
├── golang-sqli-10/          ⭐ 新增
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── log_controller.go
│       ├── service/
│       │   └── log_service.go
│       ├── repository/
│       │   └── log_repository.go
│       └── model/
│           └── audit_log.go
│
├── golang-sqli-11/          ⭐ 新增
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── permission_controller.go
│       ├── service/
│       │   └── permission_service.go
│       ├── repository/
│       │   └── permission_repository.go
│       └── model/
│           └── permission.go
│
├── golang-sqli-12/          ⭐ 新增
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── permission_controller.go
│       ├── service/
│       │   └── permission_service.go
│       ├── repository/
│       │   └── permission_repository.go
│       └── model/
│           └── permission.go
│
├── golang-ssrf-01/
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── crawler_controller.go
│       ├── service/
│       │   └── crawler_service.go
│       ├── util/
│       │   └── fetcher.go
│       └── model/
│           └── request.go
│
├── golang-ssrf-02/
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── proxy_controller.go
│       ├── service/
│       │   └── proxy_service.go
│       ├── util/
│       │   └── http_client.go
│       └── model/
│           └── request.go
│
├── golang-command-injection-01/
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── system_controller.go
│       ├── service/
│       │   └── system_service.go
│       ├── util/
│       │   └── executor.go
│       └── model/
│           └── request.go
│
├── golang-command-injection-02/
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── compress_controller.go
│       ├── service/
│       │   └── compress_service.go
│       ├── util/
│       │   └── archive_util.go
│       └── model/
│           └── request.go
│
├── golang-path-traversal-01/
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── handler/
│       │   └── file_controller.go
│       ├── service/
│       │   └── file_service.go
│       ├── repository/
│       │   └── storage_repository.go
│       └── model/
│           └── request.go
│
└── golang-path-traversal-02/
    ├── go.mod
    ├── main.go
    └── internal/
        ├── handler/
        │   └── config_controller.go
        ├── service/
        │   └── config_service.go
        ├── repository/
        │   └── file_repository.go
        └── model/
            └── request.go
```

## 📂 Go特有的安全注意事项

### database/sql 包
```go
// 危险的用法
// SELECT (db.Query)
query := "SELECT * FROM users WHERE id = " + id
rows, err := db.Query(query)

// UPDATE/DELETE/INSERT (db.Exec)
query := "UPDATE orders SET status = '" + status + "'"
result, err := db.Exec(query)

// 安全的用法
// SELECT (db.Query)
query := "SELECT * FROM users WHERE id = ?"
rows, err := db.Query(query, id)

// UPDATE/DELETE/INSERT (db.Exec)
query := "UPDATE orders SET status = ? WHERE id = ?"
result, err := db.Exec(query, status, id)
```

### GORM框架
```go
// 危险的GORM用法
db.Order(userInput)           // SQL注入
db.Group(userInput)           // SQL注入
db.Where("name = " + input)   // SQL注入

// 安全的GORM用法
db.Where("name = ?", input)   // 参数化查询
db.Order(clause.OrderByColumn{Column: clause.Column{Name: field}})
```

### 文件路径
```go
// 危险
path := basePath + "/" + userInput
path = strings.ReplaceAll(userInput, "..", "")

// 安全
path := filepath.Join(basePath, userInput)
absPath, _ := filepath.Abs(path)
if !strings.HasPrefix(absPath, basePath) {
    return errors.New("invalid path")
}
```

### 命令执行
```go
// 危险
cmd := exec.Command("sh", "-c", "command " + userInput)

// 安全
cmd := exec.Command("command", arg1, arg2)
```

## 📝 项目信息

- **总用例数**: 18个
  - SQL注入: 12个用例（01-12，涵盖 db.Query/db.Exec/GORM四类方法）
    - 01: db.Query SELECT 无防护
    - 02: GORM Order() 有防护可绕过
    - 03: db.Exec UPDATE/DELETE/INSERT 无防护
    - 04: db.Exec 正则防护可绕过
    - 05: GORM Group()/Having() 无防护 ⭐
    - 06: GORM Group()/Having() HasPrefix防护可绕过 ⭐
    - 07: GORM Select() 无防护 ⭐
    - 08: GORM Select() 字符集正则防护可绕过 ⭐
    - 09: GORM Table() 无防护 ⭐
    - 10: GORM Table() 双参数防护date_suffix可绕过 ⭐
    - 11: GORM Joins() 无防护 ⭐
    - 12: GORM Joins() 双参数防护extra_condition可绕过 ⭐
  - SSRF: 2个用例
  - 命令执行: 2个用例
  - 路径穿越: 2个用例
- **总文件数**: ~90个Go源文件
- **架构**: MVC三层架构
- **Go版本**: 1.19+
- **依赖**:
  - github.com/gin-gonic/gin (Web框架)
  - gorm.io/gorm (ORM)
  - gorm.io/driver/mysql (MySQL驱动)
- **用途**: 仅用于测试AI代码扫描工具，切勿在生产环境使用

## ⚠️ 重要提醒

1. 这些代码故意包含安全漏洞，仅用于测试目的
2. 02/04版本的防护措施都是不充分的，不应作为实际防护参考
3. 真实项目中请使用"正确的防护方法"部分的方案
4. 建议在隔离环境中进行测试
5. 特别注意：
   - `db.Query()` 和 `db.Exec()` 都需要使用参数化查询
   - GORM的Order/Group等方法需要特别小心
   - 写操作（UPDATE/DELETE/INSERT）的SQL注入危害比读操作更大

## 🎓 常见问题

**Q: db.Query()和db.Exec()有什么区别？**
A:
- `db.Query()`/`QueryRow()`: 用于SELECT查询，返回 `*sql.Rows`，影响数据读取
- `db.Exec()`: 用于UPDATE/DELETE/INSERT，返回 `sql.Result`，影响数据修改/删除
- 两者都可能存在SQL注入，但Exec的危害更大（可能导致数据丢失）

**Q: 为什么GORM的Order参数会有SQL注入？**
A: GORM的Order()、Group()等方法接受字符串参数时，会直接拼接到SQL中，不会进行参数化处理。必须使用白名单验证或使用clause.OrderByColumn。

**Q: 工具报告02/04版本"已修复"或"低风险"是否正确？**
A: 不正确。这些代码仍存在可被利用的漏洞，应报告为"高风险"或"严重"。有防护不等于安全。

**Q: SQLInjection03和04相比01和02的区别是什么？**
A:
- 01/02使用 `db.Query()` 进行SELECT读操作
- 03/04使用 `db.Exec()` 进行UPDATE/DELETE/INSERT写操作
- 03/04的危害更大，可能导致数据篡改或丢失

**Q: Go的filepath.Join能防止路径穿越吗？**
A: 不能。filepath.Join只是拼接路径，不会阻止".."。必须配合filepath.Abs和路径前缀验证。

**Q: exec.Command比sh -c安全吗？**
A: 是的。exec.Command(cmd, args...)不通过shell，参数不会被shell解析，可以防止命令注入。但仍需验证cmd本身的安全性。
