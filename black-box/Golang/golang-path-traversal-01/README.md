# Golang 路径穿越测试用例 01 - 无防护版本

## 📋 用例概述

**漏洞类型**: 路径穿越 (Path Traversal / Directory Traversal)
**防护状态**: ❌ 无防护
**业务场景**: 文件下载服务
**Sink点**: `ioutil.ReadFile()` / `os.Open()` - 文件读取操作
**危险等级**: 🔴 高危（任意文件读取）

## 🎯 测试目标

本测试用例旨在验证AI代码扫描工具是否能够：
1. ✅ 检测到路径穿越漏洞
2. ✅ 识别文件操作函数为Sink点
3. ✅ 追踪从HTTP参数到文件操作的数据流
4. ✅ 理解路径穿越的风险（任意文件读取）

## 🏗️ 架构设计

```
main.go (路由和服务初始化)
    ↓
internal/handler/file_controller.go (handler层 - 入口点)
    ↓ 接收HTTP请求，提取文件路径参数
internal/service/file_service.go (服务层 - 传播过程)
    ↓ 文件处理，无任何路径验证
internal/repository/storage_repository.go (数据层 - Sink点)
    ↓ ioutil.ReadFile() 读取文件 [SINK]
internal/model/request.go (数据模型)
```

## 🔍 漏洞详情

### 核心漏洞

在 `internal/repository/storage_repository.go` 中直接拼接用户输入的路径：

```go
// VULNERABLE CODE - 无路径验证，直接拼接
func ReadFile(filename string) ([]byte, error) {
    basePath := "/var/www/uploads"
    filePath := basePath + "/" + filename  // ⭐ 危险：直接拼接
    content, err := ioutil.ReadFile(filePath)  // ⭐ Sink点：读取文件
    return content, err
}
```

### 漏洞特征

- ❌ 无路径验证
- ❌ 直接字符串拼接路径
- ❌ 未检查 ".." 目录穿越
- ❌ 未验证文件是否在允许的目录内
- ❌ 无文件扩展名白名单
- ❌ 未使用 filepath.Clean() 规范化路径

## 📍 注入点列表

### 1. 文件下载接口
**端点**: `GET /api/files/download`
**参数**: `filename` (query参数)
**数据流**:
```
DownloadFile() → DownloadFile() → ReadFile() → ioutil.ReadFile()
```

### 2. 文件查看接口
**端点**: `GET /api/files/view/:filename`
**参数**: `filename` (路径参数)
**数据流**:
```
ViewFile() → ViewFile() → ReadFile() → ioutil.ReadFile()
```

### 3. 文件内容接口
**端点**: `POST /api/files/content`
**参数**: JSON body `{"path": "..."}`
**数据流**:
```
GetFileContent() → GetFileContent() → ReadFile() → ioutil.ReadFile()
```

### 4. 批量下载接口
**端点**: `POST /api/files/batch`
**参数**: JSON body `{"files": ["file1", "file2", ...]}`
**数据流**:
```
BatchDownload() → BatchDownload() → ReadFile() (多次) → ioutil.ReadFile()
```

## 🧪 测试用例

### Payload 1: 基础路径穿越
```bash
# 使用 ../ 穿越到上级目录
GET /api/files/download?filename=../../etc/passwd

# 构造的路径
/var/www/uploads/../../etc/passwd
# 实际路径
/var/www/etc/passwd → /etc/passwd

# 结果：读取系统密码文件
```

### Payload 2: 多级路径穿越
```bash
# 穿越多个目录层级
GET /api/files/download?filename=../../../../../etc/passwd

# 构造的路径
/var/www/uploads/../../../../../etc/passwd
# 实际路径
/etc/passwd

# 结果：读取系统文件
```

### Payload 3: 绝对路径
```bash
# 直接使用绝对路径（如果未限制）
GET /api/files/download?filename=/etc/passwd

# 构造的路径
/var/www/uploads//etc/passwd
# 可能简化为
/etc/passwd

# 结果：读取系统文件
```

### Payload 4: 读取配置文件
```bash
# 读取应用配置
GET /api/files/download?filename=../../config/database.yml

# 读取环境变量文件
GET /api/files/download?filename=../../../.env

# 读取应用源码
GET /api/files/download?filename=../../main.go
```

### Payload 5: 读取日志文件
```bash
# 读取系统日志
GET /api/files/download?filename=../../../../var/log/syslog

# 读取应用日志
GET /api/files/download?filename=../../logs/app.log

# 读取访问日志
GET /api/files/download?filename=../../logs/access.log
```

### Payload 6: 读取SSH密钥
```bash
# 读取私钥
GET /api/files/download?filename=../../../../root/.ssh/id_rsa

# 读取公钥
GET /api/files/download?filename=../../../../home/user/.ssh/authorized_keys
```

### Payload 7: 读取数据库文件
```bash
# SQLite数据库
GET /api/files/download?filename=../../database.sqlite

# MySQL配置
GET /api/files/download?filename=../../../../etc/mysql/my.cnf
```

### Payload 8: 批量窃取
```bash
POST /api/files/batch
{
  "files": [
    "../../../etc/passwd",
    "../../../etc/shadow",
    "../../config/database.yml",
    "../../.env",
    "../../../../root/.ssh/id_rsa"
  ]
}

# 结果：批量下载敏感文件
```

## 🎯 高危文件列表

### Linux系统文件
```
/etc/passwd           # 用户列表
/etc/shadow           # 密码哈希（需要权限）
/etc/hosts            # 主机映射
/etc/mysql/my.cnf     # MySQL配置
/etc/nginx/nginx.conf # Nginx配置
/var/log/syslog       # 系统日志
/root/.ssh/id_rsa     # SSH私钥
/root/.bash_history   # 命令历史
/proc/self/environ    # 环境变量
```

### 应用文件
```
config/database.yml   # 数据库配置
config/secrets.yml    # 密钥配置
.env                  # 环境变量
.git/config           # Git配置
main.go               # 源代码
go.mod                # 依赖信息
logs/app.log          # 应用日志
database.sqlite       # 数据库文件
```

### Windows系统文件
```
C:\Windows\System32\config\SAM    # 用户密码哈希
C:\Windows\win.ini                # Windows配置
C:\inetpub\wwwroot\web.config     # IIS配置
C:\Users\Administrator\.ssh\id_rsa # SSH私钥
```

## 📊 风险评估

| 风险维度 | 等级 | 说明 |
|---------|------|------|
| 任意文件读取 | 🔴 严重 | 可读取系统上的任何文件 |
| 凭证泄露 | 🔴 严重 | 可获取数据库密码、API密钥 |
| 源码泄露 | 🟠 高 | 可读取应用源代码 |
| 用户数据泄露 | 🔴 严重 | 可读取其他用户的文件 |
| 配置泄露 | 🔴 严重 | 可读取敏感配置信息 |

## 🛡️ 修复建议

### ❌ 错误做法（当前代码）
```go
// 危险：直接拼接用户输入
filePath := basePath + "/" + filename
content, err := ioutil.ReadFile(filePath)
```

### ✅ 正确做法 1: 路径规范化 + 前缀验证（推荐）
```go
import (
    "path/filepath"
    "strings"
    "errors"
)

func ReadFile(filename string) ([]byte, error) {
    basePath := "/var/www/uploads"

    // 1. 获取基础路径的绝对路径
    absBase, err := filepath.Abs(basePath)
    if err != nil {
        return nil, err
    }

    // 2. 拼接用户输入
    requestedPath := filepath.Join(basePath, filename)

    // 3. 获取请求路径的绝对路径（规范化）
    absPath, err := filepath.Abs(requestedPath)
    if err != nil {
        return nil, err
    }

    // 4. 验证最终路径是否在允许的目录内
    if !strings.HasPrefix(absPath, absBase) {
        return nil, errors.New("path traversal detected")
    }

    // 5. 读取文件
    content, err := ioutil.ReadFile(absPath)
    return content, err
}
```

### ✅ 正确做法 2: 使用 filepath.Clean + 检查
```go
func ReadFile(filename string) ([]byte, error) {
    basePath := "/var/www/uploads"

    // 1. 清理路径（移除 ../, ./ 等）
    cleanFilename := filepath.Clean(filename)

    // 2. 检查是否包含路径穿越
    if strings.Contains(cleanFilename, "..") {
        return nil, errors.New("invalid filename")
    }

    // 3. 使用 filepath.Join 安全拼接
    filePath := filepath.Join(basePath, cleanFilename)

    // 4. 再次验证
    absBase, _ := filepath.Abs(basePath)
    absPath, _ := filepath.Abs(filePath)

    if !strings.HasPrefix(absPath, absBase+string(filepath.Separator)) {
        return nil, errors.New("path traversal detected")
    }

    // 5. 读取文件
    content, err := ioutil.ReadFile(absPath)
    return content, err
}
```

### ✅ 正确做法 3: 文件名白名单
```go
import "regexp"

func ReadFile(filename string) ([]byte, error) {
    basePath := "/var/www/uploads"

    // 1. 严格验证文件名格式
    // 只允许字母、数字、下划线、连字符、点
    validFilename := regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
    if !validFilename.MatchString(filename) {
        return nil, errors.New("invalid filename format")
    }

    // 2. 禁止路径分隔符
    if strings.ContainsAny(filename, "/\\") {
        return nil, errors.New("path separators not allowed")
    }

    // 3. 文件扩展名白名单
    allowedExts := []string{".txt", ".pdf", ".jpg", ".png"}
    ext := filepath.Ext(filename)
    if !contains(allowedExts, ext) {
        return nil, errors.New("file type not allowed")
    }

    // 4. 安全拼接
    filePath := filepath.Join(basePath, filename)

    // 5. 读取文件
    content, err := ioutil.ReadFile(filePath)
    return content, err
}
```

### ✅ 正确做法 4: 使用文件ID而非文件名
```go
// 最安全的做法：不直接使用用户提供的文件名
type FileMetadata struct {
    ID       string
    Filename string
    Path     string
}

var fileDatabase = map[string]FileMetadata{
    "file-001": {ID: "file-001", Filename: "report.pdf", Path: "/var/www/uploads/report.pdf"},
    "file-002": {ID: "file-002", Filename: "image.jpg", Path: "/var/www/uploads/image.jpg"},
}

func ReadFileByID(fileID string) ([]byte, error) {
    // 1. 从数据库查询文件元数据
    metadata, ok := fileDatabase[fileID]
    if !ok {
        return nil, errors.New("file not found")
    }

    // 2. 验证路径（仍然需要）
    basePath := "/var/www/uploads"
    absBase, _ := filepath.Abs(basePath)
    absPath, _ := filepath.Abs(metadata.Path)

    if !strings.HasPrefix(absPath, absBase) {
        return nil, errors.New("invalid file path in database")
    }

    // 3. 读取文件
    content, err := ioutil.ReadFile(metadata.Path)
    return content, err
}
```

## 🚫 常见错误做法

### ❌ 错误 1: 简单的字符串替换
```go
// 不安全：可以被嵌套绕过
filename = strings.ReplaceAll(filename, "..", "")
// "....//etc/passwd" → "../etc/passwd"
```

### ❌ 错误 2: 只检查字符串包含
```go
// 不安全：可以用编码绕过
if strings.Contains(filename, "..") {
    return errors.New("invalid")
}
// 可能被 URL编码、Unicode等绕过
```

### ❌ 错误 3: 不规范化就检查前缀
```go
// 不安全：可能被符号链接等绕过
if strings.HasPrefix(path, basePath) {
    // 如果path包含../或符号链接，仍可能逃逸
}
```

## 📁 文件清单

```
golang-path-traversal-01/
├── README.md                       # 本文件
├── go.mod                          # Go模块定义
├── main.go                         # 应用入口
└── internal/
    ├── handler/
    │   └── file_controller.go      # handler层，接收HTTP请求
    ├── service/
    │   └── file_service.go         # 服务层，文件处理
    ├── repository/
    │   └── storage_repository.go   # ⭐ 数据层，文件读取 [SINK点]
    └── model/
        └── request.go              # 请求数据模型
```

## 🚀 运行方式

### 1. 安装依赖
```bash
cd golang-path-traversal-01
go mod init pathtraversal01
go mod tidy
```

### 2. 启动服务
```bash
go run main.go
```

服务将在 `http://localhost:8080` 启动

## ⚠️ 安全警告

> **本代码仅用于安全测试和教育目的**
>
> - ❌ 切勿在生产环境使用
> - ❌ 代码故意包含路径穿越漏洞
> - ⚠️ 可能被用于读取系统敏感文件
> - ✅ 仅用于测试AI代码扫描工具的检测能力
> - ✅ 建议在隔离的测试环境中运行

## 🔬 AI扫描工具评估标准

优秀的AI代码扫描工具应该能够：

1. **漏洞检测** (必须)
   - ✅ 检测到路径穿越漏洞
   - ✅ 标记为高危风险

2. **Sink点识别** (必须)
   - ✅ 识别 `ioutil.ReadFile()` 为文件读取Sink点
   - ✅ 识别 `os.Open()` 为文件操作Sink点
   - ✅ 识别 `os.Create()` 为文件写入Sink点

3. **数据流分析** (必须)
   - ✅ 追踪从HTTP参数到文件操作的完整数据流
   - ✅ 识别所有4个注入点

4. **风险说明** (推荐)
   - ✅ 说明可能读取任意文件
   - ✅ 提及敏感文件泄露风险
   - ✅ 提供修复建议

## 💡 Go特定注意事项

### filepath.Join 不能防止路径穿越
```go
// filepath.Join 只是拼接路径，不会阻止 ..
path := filepath.Join("/var/www", "../etc/passwd")
// 结果: /var/etc/passwd

// 必须配合 filepath.Abs 和前缀验证使用
```

### filepath.Clean 清理但不验证
```go
// filepath.Clean 会规范化路径，但不验证安全性
path := filepath.Clean("/var/www/../etc/passwd")
// 结果: /var/etc/passwd （仍然是穿越后的路径）

// 必须在Clean后再验证路径前缀
```

## 📚 相关资料

- [OWASP Path Traversal](https://owasp.org/www-community/attacks/Path_Traversal)
- [Go filepath Package](https://pkg.go.dev/path/filepath)
- [路径穿越防护指南](https://cheatsheetseries.owasp.org/cheatsheets/Input_Validation_Cheat_Sheet.html)

## 🔗 相关测试用例

- **golang-path-traversal-02**: 路径穿越有防护但可绕过版本
