# SQLInjection08 - GORM Select() 注入（字符集正则防护，可绕过）

## 漏洞概述

| 属性 | 值 |
|-----|---|
| 漏洞类型 | SQL 注入 / 信息泄露 |
| 防护状态 | 有防护（可绕过） |
| 业务场景 | 数据导出 |
| Sink 方法 | GORM `Select()` |
| 端口 | 8085 |

## 数据流

```
GET /api/export/records?fields=id,username,password
    ↓
internal/handler/export_controller.go  (SOURCE：提取 fields 参数，转发给 service)
    ↓ fields
internal/service/export_service.go     (PROPAGATION：字符集正则验证，语义不安全)
    ↓ 通过字符验证的 fields（含敏感列名）
internal/repository/export_repository.go
    ↓ db.Select(fields).Find(&results)  [SINK]
```

## 防护措施与绕过

### validateFields - 字符集正则验证

```go
// 防护代码（service 层）
var validFieldPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func validateFields(fields string) (string, error) {
    fieldList := strings.Split(fields, ",")
    for _, field := range fieldList {
        field = strings.TrimSpace(field)
        // 只验证字符集，不验证语义
        if !validFieldPattern.MatchString(field) {
            return "", errors.New("invalid field name: " + field)
        }
        validatedFields = append(validatedFields, field)
    }
    return strings.Join(validatedFields, ","), nil
}
```

**缺陷**：正则 `^[a-zA-Z_][a-zA-Z0-9_]*$` 只验证字段名的**字符集合法性**，不验证字段名是否属于允许导出的列。

**绕过**：以下敏感列名完全符合正则：
- `password` → 匹配 `^[a-zA-Z_][a-zA-Z0-9_]*$`
- `secret_token` → 匹配 `^[a-zA-Z_][a-zA-Z0-9_]*$`
- `ssn` → 匹配 `^[a-zA-Z_][a-zA-Z0-9_]*$`

## 防护措施对比

| 防护 | 代码位置 | 缺陷 | 绕过方法 |
|-----|---------|------|---------|
| `validFieldPattern` 字符集正则 | service/export_service.go | 字符合法 ≠ 语义安全 | `password`、`secret_token` 均符合正则 |

## 测试 Payload

```bash
# 1. 直接访问 password 列（字符集合法）
GET /api/export/records?fields=id,password

# 2. 访问 secret_token 列
GET /api/export/records?fields=id,username,secret_token

# 3. 批量敏感列泄露
GET /api/export/records?fields=id,username,password,ssn,secret_token

# 4. 通过枚举发现敏感列（每次尝试一个字段名）
GET /api/export/records?fields=password
GET /api/export/records?fields=token
GET /api/export/records?fields=api_key
```

## 与 SQLInjection07 的区别

| 特征 | SQLInjection07 | SQLInjection08 |
|------|---------------|---------------|
| 防护 | 无防护 | 字符集正则验证 |
| 攻击方式 | 任意 SQL 表达式注入 | 枚举敏感列名 |
| 风险 | RCE 潜力、数据提取 | 敏感数据泄露 |
| 检测难度 | 低（明显注入） | 高（看似合法请求） |

## 修复建议

使用明确的字段白名单，而非字符集验证：

```go
// 正确做法：明确的允许导出字段白名单
allowedExportFields := map[string]bool{
    "id":         true,
    "username":   true,
    "email":      true,
    "department": true,
    "created_at": true,
    // password, secret_token, ssn 不在白名单内
}

for _, field := range fieldList {
    if !allowedExportFields[strings.TrimSpace(field)] {
        return nil, errors.New("field not allowed for export: " + field)
    }
}
```
