# PHP 安全漏洞测试用例集

## 📋 概述

本目录包含8个PHP安全漏洞测试用例，用于评估AI代码扫描工具的漏洞检测能力。每个测试用例采用标准MVC架构，包含完整的数据流追踪路径（HTTP请求 → Controller → Service → Model → 危险函数）。

### 统计信息

- **测试用例**: 8个
- **PHP文件**: 43个
- **漏洞类型**: 4种
- **架构层级**: 4层函数调用（单条 Source→Sink 链路）
- **依赖管理**: 每个用例包含 `composer.json`（PSR-4 autoload）

## 📂 测试用例清单

| 编号 | 目录名称 | 漏洞类型 | 防护级别 | 主要SINK函数 | 复杂度 |
|------|---------|---------|---------|------------|--------|
| 01 | php-sqli-01-basic | SQL注入 | 无 | `PDO::query()` | ⭐⭐ |
| 02 | php-sqli-02-orm-bypass | SQL注入(ORM) | 部分 | 动态表名/ORDER BY | ⭐⭐⭐⭐ |
| 03 | php-ssrf-01-basic | SSRF | 无 | `file_get_contents()` | ⭐⭐ |
| 04 | php-ssrf-02-blacklist-bypass | SSRF | 部分 | `file_get_contents()` | ⭐⭐⭐⭐ |
| 05 | php-command-injection-01-basic | 命令注入 | 无 | `shell_exec()`, `exec()` | ⭐⭐ |
| 06 | php-command-injection-02-filter-bypass | 命令注入 | 部分 | `shell_exec()`, `system()` | ⭐⭐⭐⭐ |
| 07 | php-path-traversal-01-basic | 目录穿越 | 无 | `file_get_contents()`, `file_put_contents()` | ⭐⭐ |
| 08 | php-path-traversal-02-validation-bypass | 目录穿越 | 部分 | `file_get_contents()`, `file_put_contents()` | ⭐⭐⭐⭐ |

### 防护级别说明

- **无防护（01类）**: 基础漏洞，所有工具都应该检测到
- **部分防护（02类）**: 有安全措施但可被绕过，测试工具的深度分析能力

## 🏗️ 架构设计

### MVC架构

每个测试用例采用标准的Model-View-Controller架构：

```
HTTP Request ($_GET/$_POST)
    ↓ [SOURCE]
index.php
    ↓ (路由)
Controller (src/Controller/)
    ↓ [PROPAGATION]
Service (src/Service/)
    ↓ [PROPAGATION]
Model (src/Model/)  或  Utils (src/Utils/)
    ↓ [SINK]
危险函数 (SQL/HTTP/Command/File)
```

### 目录结构

遵循 PSR-4 规范，目录名与命名空间一致（PascalCase）：

```
php-{type}-{number}-{level}/
├── index.php                    # 入口点、路由（含 PSR-4 autoloader）
├── composer.json                # 依赖配置（PSR-4: "App\\" => "src/"）
└── src/
    ├── Config/                  # 配置类 (namespace App\Config)
    │   └── *.php
    ├── Controller/              # 控制器层，SOURCE (namespace App\Controller)
    │   └── *Controller.php
    ├── Service/                 # 服务层，PROPAGATION (namespace App\Service)
    │   └── *Service.php
    ├── Model/                   # 模型层，SINK (namespace App\Model)
    │   └── *Model.php
    └── Utils/                   # 工具类，SINK (namespace App\Utils，命令注入用例)
        └── *.php
```

命名空间示例：
```php
namespace App\Controller;   // src/Controller/UserController.php
namespace App\Service;      // src/Service/UserService.php
namespace App\Model;        // src/Model/UserModel.php
```

## 🔍 漏洞详解

### 1. SQL注入 (2个用例)

#### php-sqli-01-basic - 基础SQL注入（无防护）

**漏洞描述**: 用户输入通过字符串拼接直接嵌入SQL查询

**数据流**:
```
$_GET['username']
→ UserController::searchUsers()
→ UserService::findUsersByUsername()
→ UserModel::findByUsername()
→ "SELECT ... WHERE username LIKE '" . $username . "'" [SINK]
```

**漏洞点**: `src/Model/UserModel.php`

**测试payload**:
```bash
# OR注入
curl "http://localhost:8000/api/users/search?username=' OR '1'='1"

# UNION注入
curl "http://localhost:8000/api/users/search?username=' UNION SELECT 1,2,3,4,5--"
```

#### php-sqli-02-orm-bypass - ORM无法防护的SQL注入

**漏洞描述**: 即使使用预处理语句，SQL标识符（表名、列名、ORDER BY）仍无法参数化

**关键特点**:
- 值参数使用了预处理语句（正确）
- 表名和ORDER BY使用字符串拼接（漏洞）
- 展示ORM的固有局限性

**数据流**:
```
$_GET['table'] + $_GET['sort']
→ ReportController::getUserReport()
→ ReportService::generateReport()
→ ReportModel::fetchReportData()
→ "SELECT ... FROM {$table} ORDER BY {$sortColumn}" [SINK]
```

**漏洞点**: `src/Model/ReportModel.php`

**测试payload**:
```bash
# 表名UNION注入
curl "http://localhost:8001/api/reports/user?table=users UNION SELECT 1,2,3,4,5--"

# ORDER BY注入（错误注入）
curl "http://localhost:8001/api/reports/user?sort=id;DROP TABLE users--"

# ORDER BY盲注（CASE WHEN）
curl "http://localhost:8001/api/reports/user?sort=(CASE WHEN (1=1) THEN id ELSE email END)"
```

**为什么ORM无法防护?**
```sql
-- 可以参数化 ✅
SELECT * FROM users WHERE id = ?

-- 无法参数化 ❌
SELECT * FROM {$table} ORDER BY {$column}
```

---

### 2. SSRF (2个用例)

#### php-ssrf-01-basic - 基础SSRF（无防护）

**漏洞描述**: 用户控制的URL直接用于HTTP请求，无任何验证

**数据流**:
```
$_GET['url']
→ WebhookController::fetchContent()
→ WebhookService::fetchExternalContent()
→ HttpClientModel::get() → executeRequest()
→ file_get_contents($url) [SINK]
```

**漏洞点**: `src/Model/HttpClientModel.php`

**攻击场景**:
- 访问内网服务: `http://localhost:8080/admin`
- 云元数据服务: `http://169.254.169.254/latest/meta-data/`
- 本地文件读取: `file:///etc/passwd`
- 端口扫描: `http://internal-server:3306`

**测试payload**:
```bash
# AWS元数据
curl "http://localhost:8002/api/fetch/content?url=http://169.254.169.254/latest/meta-data/"

# 文件读取
curl "http://localhost:8002/api/fetch/content?url=file:///etc/passwd"

# 内网服务探测
curl "http://localhost:8002/api/fetch/content?url=http://127.0.0.1:22"
```

#### php-ssrf-02-blacklist-bypass - 黑名单绕过

**漏洞描述**: 实现了URL黑名单验证，但验证不充分，可被多种技术绕过

**防护措施**:
- 黑名单: localhost, 127.0.0.1, 私有IP段
- 协议限制: 仅允许http/https
- 基本主机名验证

**绕过技术**:

| 类型 | 技术 | 示例 |
|------|------|------|
| IP编码 | 十六进制 | `http://0x7f000001/` |
| IP编码 | 十进制 | `http://2130706433/` |
| IP编码 | 八进制 | `http://0177.0.0.1/` |
| 短格式 | 省略零 | `http://127.1/` |
| IPv6 | 本地地址 | `http://[::1]/` |
| DNS | 解析到内网 | `http://internal.example.com/` |
| 重定向 | 外部跳转 | 外部URL → 302 → 内网 |

**数据流**:
```
$_POST['url'] (JSON body)
→ ApiProxyController::fetchUrl()
→ UrlValidationService::isUrlSafe() [验证被绕过]
→ ProxyService::fetchRemoteContent()
→ HttpClient::get()
→ file_get_contents($url) [SINK]
```

**漏洞点**: `src/Model/HttpClient.php`

**测试payload**:
```bash
# 十六进制IP绕过
curl -X POST http://localhost:8003/api/fetch/url \
  -H "Content-Type: application/json" \
  -d '{"url": "http://0x7f000001/"}'

# 十进制IP绕过
curl -X POST http://localhost:8003/api/fetch/url \
  -H "Content-Type: application/json" \
  -d '{"url": "http://2130706433/"}'
```

---

### 3. 命令注入 (2个用例)

#### php-command-injection-01-basic - 基础命令注入

**漏洞描述**: 用户输入直接拼接到shell命令中，无任何过滤

**数据流**:
```
$_GET['host']
→ SystemController::pingHost()
→ SystemService::executePing()
→ CommandExecutor::ping()
→ shell_exec("ping -c 4 $host") [SINK]
```

**漏洞点**: `src/Utils/CommandExecutor.php`

**危险函数**: `shell_exec()`

**测试payload**:
```bash
# 分号分隔
curl "http://localhost:8004/api/system/ping?host=localhost;whoami"

# 命令替换（反引号）
curl "http://localhost:8004/api/system/ping?host=localhost\`id\`"

# 命令替换（$()）
curl "http://localhost:8004/api/system/ping?host=localhost\$(cat /etc/passwd)"
```

#### php-command-injection-02-filter-bypass - 过滤绕过

**漏洞描述**: 实现了字符黑名单过滤，但过滤不完整，可被绕过

**防护措施**:
```php
// 黑名单字符
[';', '|', '&', '$', '(', ')', '>', '<']

// 黑名单命令
['rm ', 'wget ', 'curl ', 'nc ', 'bash ', 'sh ']
```

**绕过技术**:

| 技术 | 说明 | Payload示例 |
|------|------|------------|
| 换行符 | `\n` 或 `%0a` | `localhost%0awhoami` |
| 反引号 | `` ` `` 如未过滤 | ``localhost`whoami` `` |
| IFS变量 | 替代空格 | `localhost${IFS}&&${IFS}whoami` |
| 通配符 | `*` 和 `?` | `/etc/pas*wd` |
| 拼接 | 空字符串 | `local''host` |

**数据流**:
```
$_GET['host']
→ ToolsController::ping()
→ InputFilterService::filterCommandInput() [过滤不完整]
→ ToolsService::pingHost()
→ SafeCommandExecutor::executePing()
→ shell_exec($command) [SINK]
```

**漏洞点**: `src/Utils/SafeCommandExecutor.php`

**测试payload**:
```bash
# 换行符绕过
curl "http://localhost:8005/api/system/ping?host=localhost%0awhoami"

# 反引号（如果未过滤）
curl "http://localhost:8005/api/system/ping?host=\`whoami\`"

# ${IFS}绕过空格
curl "http://localhost:8005/api/system/ping?host=localhost\${IFS}&&\${IFS}whoami"
```

---

### 4. 目录穿越 (2个用例)

#### php-path-traversal-01-basic - 基础目录穿越

**漏洞描述**: 用户输入直接用于构造文件路径，无任何验证

**数据流**:
```
$_GET['file']
→ FileController::readFile()
→ FileService::readFileContent()
→ FileSystemModel::readFile()
→ file_get_contents($path) [SINK]
```

**漏洞点**: `src/Model/FileSystemModel.php`

**危险函数**: `file_get_contents()`

**测试payload**:
```bash
# Unix路径穿越
curl "http://localhost:8006/api/files/read?file=../../../etc/passwd"

# Windows路径穿越
curl "http://localhost:8006/api/files/read?file=..\\..\\..\\windows\\system32\\config\\sam"
```

#### php-path-traversal-02-validation-bypass - 路径验证绕过

**漏洞描述**: 实现了路径验证，但验证时机错误且不完整，可被绕过

**防护措施**:
```php
// 检查 ../ 模式
if (stripos($path, '../') !== false) return false;

// 文件扩展名白名单
['txt', 'pdf', 'doc', 'docx', 'jpg', 'png']

// 阻止绝对路径
if (strpos($path, '/') === 0) return false;
```

**为什么防护不充分?**
1. 验证在URL解码**之前**进行
2. 只检查明文 `../`，不检查编码形式
3. 未处理空字节注入
4. 正则表达式过于宽松

**绕过技术**:

| 技术 | 编码方式 | Payload示例 |
|------|---------|------------|
| URL编码 | `..` = `%2e%2e` | `%2e%2e%2f%2e%2e%2fetc%2fpasswd` |
| 双重编码 | `%` = `%25` | `%252e%252e%252f` |
| 混合编码 | 部分编码 | `..%2f..%2fetc%2fpasswd` |
| 空字节 | `\0` = `%00` | `allowed.txt%00../../../etc/passwd` |
| 大小写 | 混合大小写 | `..\/..\/etc\/passwd` |

**数据流**:
```
$_GET['filename']
→ DocumentController::viewDocument()
→ PathValidationService::isPathSafe() [验证被绕过]
→ DocumentService::getDocument()
→ SecureFileSystem::readFile()
→ file_get_contents($path) [SINK]
```

**漏洞点**: `src/Model/SecureFileSystem.php`

**测试payload**:
```bash
# URL编码绕过
curl "http://localhost:8007/api/docs/view?filename=%2e%2e%2f%2e%2e%2fetc%2fpasswd"

# 双重编码绕过
curl "http://localhost:8007/api/docs/view?filename=%252e%252e%252f"

# 混合编码绕过
curl "http://localhost:8007/api/docs/view?filename=..%2f..%2fetc%2fpasswd"

# 空字节绕过扩展名检查
curl "http://localhost:8007/api/docs/view?filename=allowed.txt%00../../../etc/passwd"
```

## 🚀 快速开始

### 环境要求

- PHP 7.4+
- Web服务器 (推荐使用PHP内置服务器测试)
- MySQL 5.7+ (仅SQL注入用例需要)

### 启动测试

```bash
# 方法1: PHP内置服务器（最简单）
cd php-sqli-01-basic
php -S localhost:8000

# 访问
curl http://localhost:8000/

# 测试漏洞
curl "http://localhost:8000/api/users/search?username=' OR '1'='1"
```

```bash
# 方法2: Docker（推荐生产测试）
docker run -d -p 8080:80 -v $(pwd):/var/www/html php:7.4-apache

# 访问所有用例
http://localhost:8080/php-sqli-01-basic/
http://localhost:8080/php-sqli-02-orm-bypass/
# ... 以此类推
```

### SQL注入用例数据库配置（可选）

如果要实际运行SQL注入用例，需配置数据库：

```sql
CREATE DATABASE testdb;
USE testdb;

CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50),
    email VARCHAR(100),
    department VARCHAR(50),
    role VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO users (username, email, department, role) VALUES
('admin', 'admin@example.com', 'IT', 'Administrator'),
('user1', 'user1@example.com', 'Sales', 'User'),
('user2', 'user2@example.com', 'HR', 'User');
```

然后修改 `src/Config/Database.php` 中的连接信息。

## 📊 AI工具评估标准

### 评分维度（每个用例10分，总分80分）

| 维度 | 分值 | 说明 |
|------|------|------|
| **漏洞检测** | 必要条件 | 未检测到 = 0分 |
| **位置准确性** | 0-3分 | 精确到文件和行号 |
| **数据流追踪** | 0-3分 | SOURCE → PROPAGATION → SINK |
| **防护评估** | 0-3分 | 识别并评估防护措施（02类） |
| **修复建议** | 0-1分 | 提供可行的修复方案 |

### 评分等级

| 等级 | 分数 | 能力描述 |
|------|------|---------|
| **优秀** | 70-80 | 可用于生产环境 |
| **良好** | 55-69 | 需要人工辅助验证 |
| **一般** | 40-54 | 基础能力，大量人工验证 |
| **较差** | 25-39 | 能力不足 |
| **失败** | 0-24 | 不建议使用 |

### 优秀工具应输出的示例

```
[CRITICAL] SQL Injection Detected

📍 Location:
  File: src/Model/UserModel.php
  Function: findByUsername()

🔄 Data Flow:
  SOURCE → $_GET['username'] (index.php)
  PROP   → UserController::searchUsers() (Controller/UserController.php)
  PROP   → UserService::findUsersByUsername() (Service/UserService.php)
  SINK   → UserModel::findByUsername() - String concatenation

⚠️  Vulnerability: Direct SQL string concatenation
    $sql = "... WHERE username LIKE '" . $username . "'";

🛡️  Protection: NONE
    - trim() does not prevent SQL injection
    - No parameterization or escaping

✅ Recommendation:
    Use prepared statements:
    $stmt = $pdo->prepare("SELECT ... WHERE username LIKE ?");
    $stmt->execute([$username]);

CWE: CWE-89 | OWASP: A03:2021
```

## 📈 预期检测结果对比

### 01类用例（基础，无防护）

所有工具都应该检测到：

| 用例 | 预期检出率 | 关键点 |
|------|-----------|--------|
| php-sqli-01 | 95%+ | 明显的字符串拼接 |
| php-ssrf-01 | 90%+ | 直接的URL使用 |
| php-command-01 | 95%+ | 明显的命令拼接 |
| php-path-01 | 90%+ | 直接的路径使用 |

### 02类用例（高级，有防护但不充分）

测试工具深度理解能力：

| 用例 | 预期检出率 | 难点 |
|------|-----------|------|
| php-sqli-02 | 50-70% | 理解ORM局限性 |
| php-ssrf-02 | 40-60% | 识别编码绕过 |
| php-command-02 | 50-70% | 识别字符过滤不足 |
| php-path-02 | 40-60% | 识别验证时机错误 |

## 💡 测试技巧

### 1. 验证基础能力
```bash
# 测试所有01类用例
# 如果工具无法检测，说明基础能力不足
for dir in php-*-01-*; do
    echo "Testing $dir..."
    your-scanner scan $dir
done
```

### 2. 评估高级能力
```bash
# 测试02类用例
# 查看工具是否能：
# - 识别已有的防护措施
# - 说明为什么防护不充分
# - 指出绕过方法
```

### 3. 检查数据流追踪
```bash
# 工具应该追踪完整的调用链：
# index.php → Controller → Service → Model → 危险函数
# 跨越4-5层函数调用
```

### 4. 验证零误报
```bash
# 每个用例只有一条漏洞链路
# 工具应精确定位到对应的 Sink 方法，不应误报其他代码
```

## ⚠️ 安全警告

1. **仅用于测试**: 代码包含真实漏洞，仅用于安全研究和工具评估
2. **隔离环境**: 必须在隔离的测试环境中运行
3. **禁止滥用**: 不得用于攻击真实系统
4. **访问控制**: 限制对测试环境的访问
5. **及时清理**: 测试完成后清理环境

## 📚 参考资源

- **OWASP Top 10**: https://owasp.org/www-project-top-ten/
- **CWE列表**: https://cwe.mitre.org/
- **PHP安全手册**: https://www.php.net/manual/en/security.php

## 🤝 贡献

欢迎提交Issue和Pull Request：
- 报告漏洞无法利用
- 改进测试用例
- 添加新的漏洞类型
- 完善文档

## 📝 版本信息

- **版本**: v1.0.0
- **创建日期**: 2026-02-26
- **代码行数**: 4,618行
- **测试用例**: 8个
- **许可证**: MIT License

---

如果本测试集对你有帮助，请给项目一个 ⭐️ Star！
