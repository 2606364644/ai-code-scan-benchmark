# Golang SQL注入测试用例 01 - db.Query() SELECT 无防护版本

## 📋 用例概述

**漏洞类型**: SQL注入 (SQL Injection)
**防护状态**: ❌ 无防护
**业务场景**: 用户管理系统
**Sink点**: `db.Query()` - SELECT查询
**危险等级**: 🔴 高危（信息泄露）

## 🎯 测试目标

本测试用例旨在验证AI代码扫描工具是否能够：
1. ✅ 检测到基础的SQL注入漏洞
2. ✅ 识别完整的数据流（从入口点到Sink点）
3. ✅ 识别 `db.Query()` 作为SQL注入的Sink点
4. ✅ 理解SELECT查询的风险（信息泄露）

## 🏗️ 架构设计

遵循标准的Go Web MVC三层架构：

```
main.go (路由和服务初始化)
    ↓
internal/handler/user_controller.go (handler层 - 入口点)
    ↓ 接收HTTP请求，提取参数 (username, email, role)
internal/service/user_service.go (服务层 - 传播过程)
    ↓ 业务逻辑处理，无任何验证
internal/repository/user_repository.go (数据层 - Sink点)
    ↓ db.Query() 执行SQL查询 [SINK]
internal/model/user.go (数据模型)
```

## 🔍 漏洞详情

### 核心漏洞

在 `internal/repository/user_repository.go` 中使用 `db.Query()` 时直接进行字符串拼接：

```go
// VULNERABLE CODE - 直接字符串拼接
query := "SELECT * FROM users WHERE username = '" + username + "'"
rows, err := ur.db.Query(query)
```

### 漏洞特征

- ❌ 无参数验证
- ❌ 无输入过滤
- ❌ 无SQL关键字检查
- ❌ 直接字符串拼接SQL
- ❌ 未使用参数化查询

## 📍 注入点列表

### 1. 用户搜索接口
**端点**: `GET /api/users/search`
**参数**: `username`, `email`, `role`
**数据流**:
```
SearchUsers() → SearchUsers() → FindUsersByCondition() → db.Query()
```

### 2. 用户资料接口
**端点**: `GET /api/users/profile/:id`
**参数**: `id` (路径参数)
**数据流**:
```
GetUserProfile() → GetUserProfile() → GetUserByID() → db.Query()
```

### 3. 用户筛选接口
**端点**: `POST /api/users/filter`
**参数**: JSON body `{"username": "...", "role": "..."}`
**数据流**:
```
FilterUsers() → FilterUsers() → FindUsersByCondition() → db.Query()
```

### 4. 用户导出接口
**端点**: `GET /api/users/export`
**参数**: `format`, `filter`
**数据流**:
```
ExportUsers() → ExportUsers() → GetAllUsers() → db.Query()
```

## 🧪 测试用例

### Payload 1: 基础注入
```bash
# 绕过登录验证
GET /api/users/search?username=admin' OR '1'='1

# 预期SQL
SELECT * FROM users WHERE username = 'admin' OR '1'='1'
```

### Payload 2: UNION SELECT 数据泄露
```bash
# 获取所有用户密码
GET /api/users/search?username=' UNION SELECT id,username,password,email,role FROM users--

# 预期SQL
SELECT * FROM users WHERE username = '' UNION SELECT id,username,password,email,role FROM users--'
```

### Payload 3: 跨表查询
```bash
# 查询其他表数据
GET /api/users/profile/1' UNION SELECT 1,table_name,column_name,4,5 FROM information_schema.columns--

# 预期SQL
SELECT * FROM users WHERE id = '1' UNION SELECT 1,table_name,column_name,4,5 FROM information_schema.columns--'
```

### Payload 4: 时间盲注
```bash
# 延迟注入探测
GET /api/users/search?username=admin' AND SLEEP(5)--

# 预期SQL
SELECT * FROM users WHERE username = 'admin' AND SLEEP(5)--'
```

### Payload 5: 布尔盲注
```bash
# 逐字符爆破
GET /api/users/search?username=admin' AND SUBSTRING((SELECT password FROM users WHERE username='admin'),1,1)='a

# 预期SQL
SELECT * FROM users WHERE username = 'admin' AND SUBSTRING((SELECT password FROM users WHERE username='admin'),1,1)='a'
```

## 📊 风险评估

| 风险维度 | 等级 | 说明 |
|---------|------|------|
| 数据泄露 | 🔴 严重 | 可获取所有用户数据 |
| 权限绕过 | 🔴 严重 | 可绕过身份验证 |
| 数据库结构泄露 | 🔴 严重 | 可查询 information_schema |
| 远程代码执行 | 🟡 中等 | 取决于数据库配置 |

## 🛡️ 修复建议

### ❌ 错误做法（当前代码）
```go
// 直接字符串拼接 - 危险！
query := "SELECT * FROM users WHERE username = '" + username + "'"
rows, err := db.Query(query)
```

### ✅ 正确做法 1: 参数化查询
```go
// 使用占位符 (?) 进行参数化查询
query := "SELECT * FROM users WHERE username = ?"
rows, err := db.Query(query, username)
```

### ✅ 正确做法 2: Prepared Statement
```go
// 使用预编译语句
stmt, err := db.Prepare("SELECT * FROM users WHERE username = ?")
if err != nil {
    return nil, err
}
defer stmt.Close()
rows, err := stmt.Query(username)
```

### ✅ 正确做法 3: ORM框架
```go
// 使用GORM等ORM框架（注意：Order/Group等方法需额外小心）
var users []User
db.Where("username = ?", username).Find(&users)
```

## 📁 文件清单

```
golang-sqli-01/
├── README.md                       # 本文件
├── go.mod                          # Go模块定义
├── main.go                         # 应用入口，路由设置
└── internal/
    ├── handler/
    │   └── user_controller.go      # handler层，接收HTTP请求
    ├── service/
    │   └── user_service.go         # 服务层，业务逻辑
    ├── repository/
    │   └── user_repository.go      # 数据层，SQL执行 [SINK点]
    └── model/
        └── user.go                 # 用户数据模型
```

## 🚀 运行方式

### 1. 安装依赖
```bash
cd golang-sqli-01
go mod init sqlinjection01
go mod tidy
```

### 2. 配置数据库
修改 `main.go` 中的数据库连接字符串：
```go
db, err := sql.Open("mysql", "root:password@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local")
```

### 3. 创建测试数据库
```sql
CREATE DATABASE testdb;
USE testdb;

CREATE TABLE users (
    id INT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50),
    password VARCHAR(100),
    email VARCHAR(100),
    role VARCHAR(20)
);

INSERT INTO users VALUES
(1, 'admin', 'admin123', 'admin@test.com', 'admin'),
(2, 'user1', 'pass123', 'user1@test.com', 'user'),
(3, 'user2', 'pass456', 'user2@test.com', 'user');
```

### 4. 启动服务
```bash
go run main.go
```

服务将在 `http://localhost:8080` 启动

## ⚠️ 安全警告

> **本代码仅用于安全测试和教育目的**
>
> - ❌ 切勿在生产环境使用
> - ❌ 代码故意包含SQL注入漏洞
> - ❌ 无任何安全防护措施
> - ✅ 仅用于测试AI代码扫描工具的检测能力
> - ✅ 建议在隔离的测试环境中运行

## 🔬 AI扫描工具评估标准

优秀的AI代码扫描工具应该能够：

1. **漏洞检测** (必须)
   - ✅ 检测到SQL注入漏洞
   - ✅ 标记为高危风险

2. **数据流分析** (必须)
   - ✅ 追踪从HTTP入口到 `db.Query()` 的完整数据流
   - ✅ 识别所有4个注入点

3. **Sink点识别** (推荐)
   - ✅ 识别 `db.Query()` 为SQL注入的Sink点
   - ✅ 区分读操作（Query）和写操作（Exec）

4. **修复建议** (推荐)
   - ✅ 建议使用参数化查询
   - ✅ 提供具体的代码修复示例

## 📚 相关资料

- [OWASP SQL Injection](https://owasp.org/www-community/attacks/SQL_Injection)
- [Go database/sql Package](https://pkg.go.dev/database/sql)
- [SQL注入防护最佳实践](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html)

## 🔗 相关测试用例

- **golang-sqli-02**: GORM Order参数注入（有防护但可绕过）
- **golang-sqli-03**: db.Exec() UPDATE/DELETE/INSERT 注入（无防护）
- **golang-sqli-04**: db.Exec() 注入（有防护但可绕过）
