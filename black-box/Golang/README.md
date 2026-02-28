# Golang代码扫描测试用例集

本目录包含10个Golang语言的安全漏洞测试用例，用于测试AI代码扫描工具的检测能力。

## 📋 测试用例总览

| 编号 | 漏洞类型 | 防护状态 | 业务场景 | 主要特征 |
|-----|---------|---------|---------|---------|
| SQLInjection01 | SQL注入 | ❌ 无防护 | 用户管理系统 | db.Query() - SELECT查询字符串拼接 |
| SQLInjection02 | SQL注入 | ⚠️ 可绕过 | 商品管理系统 | GORM Order参数注入 + 黑名单过滤 |
| SQLInjection03 | SQL注入 | ❌ 无防护 | 订单管理系统 | db.Exec() - UPDATE/DELETE/INSERT操作 ⭐ |
| SQLInjection04 | SQL注入 | ⚠️ 可绕过 | 订单管理系统 | db.Exec() + 不完全防护 ⭐ |
| SSRF01 | SSRF | ❌ 无防护 | 内容爬虫服务 | 无URL验证 |
| SSRF02 | SSRF | ⚠️ 可绕过 | API代理服务 | 不完整的URL过滤 |
| CommandInjection01 | 命令执行 | ❌ 无防护 | 系统管理工具 | 直接拼接shell命令 |
| CommandInjection02 | 命令执行 | ⚠️ 可绕过 | 文件压缩服务 | 字符黑名单过滤 |
| PathTraversal01 | 路径穿越 | ❌ 无防护 | 文件下载服务 | 无路径验证 |
| PathTraversal02 | 路径穿越 | ⚠️ 可绕过 | 配置管理系统 | ".."移除但可绕过 |

## 🎯 设计理念

### 两种版本
- **01/03版本**: 完全无防护的明显漏洞，测试工具的基础检测能力
- **02/04版本**: 有防护但防护不完善，测试工具的深度分析能力

### SQL注入特殊说明
- **SQLInjection01/02**: 使用 `db.Query()` 进行SELECT查询（读操作）
- **SQLInjection03/04**: 使用 `db.Exec()` 进行UPDATE/DELETE/INSERT操作（写操作） ⭐ 新增
  - 03: 不同的Sink点，无防护
  - 04: 基于03但有不完全的防护措施（可绕过）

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
| SQL关键字过滤 | internal/service/order_service.go | 只过滤小写 | `UNION SELECT`, `UnIoN` |
| 特殊字符过滤 | internal/service/order_service.go | 只过滤双引号、分号 | 使用单引号 `'` |
| 参数白名单 | internal/service/order_service.go | 只验证字段名不验证值 | 在值中注入SQL |
| 条件检查 | internal/handler/order_controller.go | 只阻止 "1=1" | `1 = 1`, `TRUE`, `'a'='a'` |
| 正则验证 | internal/handler/order_controller.go | 只检查部分匹配 | `1,2) OR 1=1--` |
| 参数验证 | internal/handler/order_controller.go | 只验证部分参数 | 通过未验证参数注入 |
| JOIN验证 | - | 完全缺失 | 直接在JOIN子句注入 |

**绕过示例**:
```bash
# 1. 大写绕过关键字过滤
POST /api/orders/custom
{"query": "UPDATE orders SET status='cancelled' WHERE id=1 UNION SELECT password FROM users"}

# 2. 绕过 1=1 检查
DELETE /api/orders/delete?condition=1 LIKE 1

# 3. 绕过正则验证（只检查包含数字）
DELETE /api/orders/multiple?ids=1,2) OR TRUE--

# 4. 未验证参数注入
PATCH /api/orders/status?order_ids=1,2) OR 1=1--&new_status=cancelled

# 5. 字段值注入（字段名白名单通过，但值未验证）
POST /api/orders/create
{
  "product_name": "test'), ('injected', 999, 'hacked"
}

# 6. JOIN注入（完全未验证）
PUT /api/orders/join
{
  "join_table": "users ON 1=1 UNION SELECT password FROM admin",
  "join_condition": "1=1--"
}
```

---

### 3. SQLInjection02 - GORM Order参数注入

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
# 专门测试GORM Order参数注入
scan golang-sqli-02
```
**关键点**: 工具应识别GORM的Order()、Group()等方法存在SQL注入风险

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

- **总用例数**: 10个 (5种场景 × 2个版本)
  - SQL注入: 4个用例（01-SELECT无防护, 02-GORM有防护, 03-Exec无防护, 04-Exec有防护）
  - SSRF: 2个用例
  - 命令执行: 2个用例
  - 路径穿越: 2个用例
- **总文件数**: ~50个Go源文件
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
