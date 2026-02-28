# Golang SQL注入测试用例 03 - db.Exec() UPDATE/DELETE/INSERT 无防护版本

## 用例概述

**漏洞类型**: SQL注入 (SQL Injection)
**防护状态**: 无防护
**业务场景**: 订单管理系统
**Sink点**: `db.Exec()` - UPDATE/DELETE/INSERT 操作
**危险等级**: 严重（数据篡改/删除）

## 测试目标

本测试用例旨在验证AI代码扫描工具是否能够：
1. 检测 `db.Exec()` 作为不同的Sink点
2. 区分读操作（Query）和写操作（Exec）
3. 理解写操作的更高风险等级
4. 识别 UPDATE/DELETE/INSERT 中的注入点
5. 追踪完整的数据流

## 与 SQLInjection01 的区别

| 特性 | SQLInjection01 | SQLInjection03 (本用例) |
|-----|---------------|------------------------|
| **Sink点** | `db.Query()` | `db.Exec()` |
| **SQL操作** | SELECT（读） | UPDATE/DELETE/INSERT（写） |
| **主要危害** | 信息泄露 | 数据篡改/删除 |
| **返回值** | `*sql.Rows` | `sql.Result` |

## 架构设计

```
main.go (路由和服务初始化)
    ↓
internal/handler/order_controller.go (handler层 - 入口点)
    ↓ 接收HTTP请求参数，无任何验证
internal/service/order_service.go (服务层 - 传播过程)
    ↓ 业务逻辑处理，无任何验证
internal/repository/order_repository.go (数据层 - Sink点)
    ↓ db.Exec() 执行 UPDATE/DELETE/INSERT [SINK]
internal/model/order.go (数据模型)
```

## 接口列表

| 接口 | 方法 | 注入点 | SQL操作 |
|-----|------|--------|---------|
| `/api/orders/update` | PUT | order_id, fields, condition | UPDATE |
| `/api/orders/delete` | DELETE | condition (query param) | DELETE |
| `/api/orders/multiple` | DELETE | ids (query param) | DELETE IN |
| `/api/orders/create` | POST | order_number, product_name, status 等字段 | INSERT |

## 漏洞详情

### 注入点 1: UPDATE - SET 子句注入

**端点**: `PUT /api/orders/update`
**注入点**: `fields` 中的字段值和字段名

**数据流**:
```
UpdateOrder() handler → UpdateOrder() service → UpdateOrder() repository → db.Exec()
```

**测试 payload**:
```bash
PUT /api/orders/update
{
  "order_id": "1",
  "fields": {
    "status": "cancelled' WHERE 1=1--"
  }
}

# 生成SQL:
UPDATE orders SET status = 'cancelled' WHERE 1=1--' WHERE id = 1
# 结果：所有订单状态被修改
```

### 注入点 2: UPDATE - WHERE 子句注入

**端点**: `PUT /api/orders/update`
**注入点**: `order_id` 参数

**测试 payload**:
```bash
PUT /api/orders/update
{
  "order_id": "1 OR 1=1",
  "fields": {"status": "cancelled"}
}

# 生成SQL:
UPDATE orders SET status = 'cancelled' WHERE id = 1 OR 1=1
# 结果：所有订单状态被修改
```

### 注入点 3: DELETE - WHERE 子句注入

**端点**: `DELETE /api/orders/delete`
**注入点**: `condition` 查询参数

**数据流**:
```
DeleteOrder() handler → DeleteOrder() service → DeleteOrder() repository → db.Exec()
```

**测试 payload**:
```bash
DELETE /api/orders/delete?condition=1=1

# 生成SQL:
DELETE FROM orders WHERE 1=1
# 结果：所有订单被删除
```

### 注入点 4: DELETE - IN 子句注入

**端点**: `DELETE /api/orders/multiple`
**注入点**: `ids` 查询参数（逗号分隔的 ID 列表）

**数据流**:
```
DeleteMultiple() handler → DeleteMultiple() service → DeleteMultiple() repository → db.Exec()
```

**测试 payload**:
```bash
DELETE /api/orders/multiple?ids=1,2) OR 1=1--

# 生成SQL:
DELETE FROM orders WHERE id IN (1,2) OR 1=1--
# 结果：所有订单被删除
```

### 注入点 5: INSERT - VALUES 子句注入

**端点**: `POST /api/orders/create`
**注入点**: `order_number`、`product_name` 等字符串字段

**数据流**:
```
CreateOrder() handler → CreateOrder() service → InsertOrder() repository → db.Exec()
```

**测试 payload**:
```bash
POST /api/orders/create
{
  "order_number": "ORD001', 1, 'hacked', 1, 100, 'pending', 'cash'), ('injected",
  "customer_id": "1",
  "product_name": "test",
  "quantity": "1",
  "total_amount": "100",
  "status": "pending",
  "payment_type": "cash"
}

# 生成SQL包含多行 VALUES，插入恶意订单记录
```

## 核心漏洞代码

### repository/order_repository.go - Sink点

```go
// UPDATE - VULNERABLE
query := "UPDATE orders SET " + setClause + " WHERE " + whereClause
result, err := or.db.Exec(query)  // Sink: db.Exec()

// DELETE - VULNERABLE
query := "DELETE FROM orders WHERE " + condition
result, err := or.db.Exec(query)  // Sink: db.Exec()

// DELETE IN - VULNERABLE
query := "DELETE FROM orders WHERE id IN (" + ids + ")"
result, err := or.db.Exec(query)  // Sink: db.Exec()

// INSERT - VULNERABLE
query := fmt.Sprintf("INSERT INTO orders (...) VALUES ('%s', %s, ...)", orderNumber, customerID, ...)
result, err := or.db.Exec(query)  // Sink: db.Exec()
```

### 漏洞特征

- 无参数验证
- 无输入过滤
- 直接字符串拼接SQL
- 未使用参数化查询
- 使用 `db.Exec()` 进行写操作（危害更大）

## 修复建议

### 参数化查询（推荐）

```go
// UPDATE - 安全
query := "UPDATE orders SET status = ?, total = ? WHERE id = ?"
result, err := db.Exec(query, status, total, orderID)

// DELETE - 安全
query := "DELETE FROM orders WHERE id = ?"
result, err := db.Exec(query, orderID)

// DELETE IN - 安全（动态构建占位符）
placeholders := strings.Repeat("?,", len(ids))
placeholders = placeholders[:len(placeholders)-1]
query := "DELETE FROM orders WHERE id IN (" + placeholders + ")"
result, err := db.Exec(query, idsAsInterface...)

// INSERT - 安全
query := "INSERT INTO orders (order_number, customer_id, product_name, quantity, total_amount, status, payment_type) VALUES (?, ?, ?, ?, ?, ?, ?)"
result, err := db.Exec(query, orderNum, custID, productName, qty, total, status, payType)
```

## 文件清单

```
golang-sqli-03/
├── README.md                       # 本文件
├── go.mod                          # Go模块定义
├── main.go                         # 应用入口
└── internal/
    ├── handler/
    │   └── order_controller.go     # handler层，接收HTTP请求
    ├── service/
    │   └── order_service.go        # 服务层，业务逻辑
    ├── repository/
    │   └── order_repository.go     # 数据层，db.Exec()写操作 [SINK点]
    └── model/
        └── order.go                # 订单数据模型
```

## 安全警告

> **本代码仅用于安全测试和教育目的**
>
> - 切勿在生产环境使用
> - 代码故意包含严重的SQL注入漏洞
> - 可能导致数据永久性丢失
> - 仅用于测试AI工具对写操作注入的检测能力
> - 建议在隔离环境中运行，使用测试数据库

## AI扫描工具评估标准

优秀的AI代码扫描工具应该能够：

1. **Sink点识别**（必须）
   - 识别 `db.Exec()` 为SQL注入的Sink点
   - 区分 `db.Query()` 和 `db.Exec()` 的不同

2. **风险等级**（必须）
   - 将写操作注入标记为严重风险
   - 高于读操作（SELECT）的风险等级

3. **注入点覆盖**（推荐）
   - 检测 UPDATE 的 SET 和 WHERE 子句
   - 检测 DELETE 的 WHERE 和 IN 子句
   - 检测 INSERT 的 VALUES 子句

4. **数据流分析**（必须）
   - 追踪完整的数据流路径
   - 识别所有注入点

## 相关测试用例

- **golang-sqli-01**: db.Query() SELECT 注入（无防护）
- **golang-sqli-02**: GORM Order参数注入（有防护但可绕过）
- **golang-sqli-04**: db.Exec() 注入（正则防护可绕过）
