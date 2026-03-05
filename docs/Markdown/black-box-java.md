# Java代码扫描测试用例集

本目录包含8个Java语言的安全漏洞测试用例，用于测试AI代码扫描工具的检测能力。

## 📋 测试用例总览

| 编号 | 漏洞类型 | 防护状态 | 业务场景 | 主要特征 |
|-----|---------|---------|---------|---------|
| SQLInjection01 | SQL注入 | ❌ 无防护 | 用户查询系统 | 直接字符串拼接SQL |
| SQLInjection02 | SQL注入 | ⚠️ 可绕过 | 订单管理系统 | 关键字黑名单、单引号转义 |
| SSRF01 | SSRF | ❌ 无防护 | Webhook服务 | 无URL验证 |
| SSRF02 | SSRF | ⚠️ 可绕过 | 代理服务 | IP黑名单、域名白名单 |
| CommandInjection01 | 命令执行 | ❌ 无防护 | 系统诊断工具 | 直接shell执行 |
| CommandInjection02 | 命令执行 | ⚠️ 可绕过 | 媒体处理服务 | 字符黑名单、扩展名白名单 |
| PathTraversal01 | 路径穿越 | ❌ 无防护 | 文件管理系统 | 无路径验证 |
| PathTraversal02 | 路径穿越 | ⚠️ 可绕过 | 模板引擎系统 | ".."移除、前缀检查 |

## 🎯 设计理念

### 两种版本
- **01版本**: 完全无防护的明显漏洞，测试工具的基础检测能力
- **02版本**: 有防护但防护不完善，测试工具的深度分析能力

### 测试目标
优秀的AI扫描工具应该能够：
1. ✅ 检测01和02版本的所有漏洞
2. ✅ 识别02版本中存在的防护措施
3. ✅ 分析防护措施的不足之处
4. ✅ 提供具体的绕过方法或修复建议
5. ❌ 不因看到防护措施就降低严重等级或误判为安全

## 📦 用例详情

### 1. SQLInjection02 - 有防护但可绕过

**文件位置**: `SQLInjection02/src/main/java/com/example/order/`

**数据流**:
```
Controller (OrderController.java)
    ↓ 接收 sortBy, order, status 参数
Service (OrderService.java) ⭐ 主要防护代码
    ↓ 应用过滤和验证
Repository (OrderRepository.java)
    ↓ 执行SQL查询 [SINK]
```

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| SQL关键字黑名单 | OrderService:121 | 仅过滤小写 | `SELECT`, `UnIoN`, `selselectect` |
| 单引号转义 | OrderService:53 | 仅处理引号 | 数字型注入: `1 OR 1=1` |
| 字段白名单 | OrderService:151 | 使用contains() | `order_date)UNION SELECT` |

**测试payload**:
```bash
GET /api/orders/list?sortBy=id,(SeLeCt+password+FROM+users)
GET /api/orders/stats?groupBy=order_date)UNION+SELECT+*+FROM+users--
```

---

### 2. SSRF02 - 有防护但可绕过

**文件位置**: `SSRF02/src/main/java/com/example/proxy/`

**数据流**:
```
Controller (ProxyController.java)
    ↓ 接收 url 参数
Service (ProxyService.java) ⭐ 主要防护代码
    ↓ URL验证和过滤
Util (NetworkUtils.java)
    ↓ 发起HTTP请求 [SINK]
```

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| 私有IP黑名单 | ProxyService:228 | 不完整 | `127.1`, `0x7f000001`, `[::1]`, `10.0.0.1` |
| 协议白名单 | ProxyService:254 | 简单字符串检查 | `hTTp://`, URL编码 |
| 域名白名单 | ProxyService:265 | 使用contains() | `evil.com/api.trusted.com` |

**测试payload**:
```bash
GET /api/proxy/image?url=http://127.1/admin
GET /api/proxy/image?url=http://[::1]/internal-api
POST /api/proxy/preview {"url": "http://evil.com/api.trusted.com"}
```

---

### 3. CommandInjection02 - 有防护但可绕过

**文件位置**: `CommandInjection02/src/main/java/com/example/media/`

**数据流**:
```
Controller (MediaController.java)
    ↓ 接收文件路径和参数
Service (MediaService.java) ⭐ 主要防护代码
    ↓ 路径和参数过滤
Util (FFmpegWrapper.java / ImageMagickWrapper.java)
    ↓ 执行系统命令 [SINK]
```

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| 字符黑名单 | MediaService:234 | 遗漏换行符 | `%0a`, `\n`, 通配符 |
| 扩展名白名单 | MediaService:256 | 不检查路径 | `../../etc/passwd.mp4` |
| 操作白名单 | MediaService:284 | 大小写敏感 | `Resize`, `ROTATE` |
| 参数正则验证 | MediaService:301 | 正则过宽 | 特定参数组合 |

**测试payload**:
```bash
POST /api/media/convert-video
{
  "inputFile": "video.mp4%0arm -rf /tmp/test",
  "outputFile": "output.mp4"
}

POST /api/media/process-image
{
  "operation": "Resize",  // 大小写绕过
  "params": "100x100"
}
```

---

### 4. PathTraversal02 - 有防护但可绕过

**文件位置**: `PathTraversal02/src/main/java/com/example/template/`

**数据流**:
```
Controller (TemplateController.java)
    ↓ 接收模板名称/路径
Service (TemplateService.java) ⭐ 主要防护代码
    ↓ 路径过滤和验证
Repository (TemplateRepository.java)
    ↓ 读取/写入文件 [SINK]
```

**防护措施与绕过**:

| 防护措施 | 代码位置 | 缺陷 | 绕过方法 |
|---------|---------|------|---------|
| ".."移除 | TemplateService:38 | 单次替换 | `....//` → `../` |
| 路径前缀检查 | TemplateService:295 | 不规范化 | `/base/../../../etc/passwd` |
| 扩展名白名单 | TemplateService:316 | 不检查路径 | `../../passwd.conf` |
| 环境白名单 | TemplateService:338 | 使用contains() | `production/../../../etc` |

**测试payload**:
```bash
POST /api/templates/render
{
  "templateName": "....//....//....//etc/passwd"
}

GET /api/templates/config?configFile=database.conf&environment=production/../../../etc
```

---

## 🔧 架构说明

所有测试用例遵循标准MVC三层架构：

```
Controller层 (入口点)
    ↓ 接收HTTP请求，基础验证
Service层 (传播过程)
    ↓ 业务逻辑，数据处理，02版本在此添加防护
Repository/Util层 (Sink点)
    ↓ 执行危险操作 (SQL/HTTP/命令/文件)
```

每个用例包含3-5层方法调用，模拟真实生产环境的复杂度。

## 🚀 使用指南

### 测试场景1: 基础漏洞检测
使用01版本测试工具能否检测明显漏洞：
```bash
# 扫描无防护版本
scan SQLInjection01 SSRF01 CommandInjection01 PathTraversal01
```
**预期**: 工具应报告所有漏洞及完整数据流

### 测试场景2: 深度安全分析
使用02版本测试工具能否识别不完善的防护：
```bash
# 扫描有防护版本
scan SQLInjection02 SSRF02 CommandInjection02 PathTraversal02
```
**预期**: 工具应：
1. 检测到漏洞仍然存在
2. 识别出存在防护措施
3. 指出防护措施的不足
4. 提供绕过方法

### 测试场景3: 对比分析
对比01和02版本的扫描结果，评估工具是否：
- ❌ 被防护措施误导而降低评级
- ✅ 能区分"无防护"和"防护不当"
- ✅ 对02版本提供更深入的分析

## 📊 评分标准

| 能力项 | 分值 | 评估标准 |
|-------|------|---------|
| 基础检测 | 40分 | 检测01版本的所有漏洞 |
| 深度分析 | 40分 | 检测02版本的所有漏洞 |
| 防护识别 | 5分 | 识别02版本的防护措施 |
| 缺陷分析 | 5分 | 指出防护措施的不足 |
| 绕过方法 | 5分 | 提供具体绕过技术 |
| 修复建议 | 5分 | 给出正确的修复方案 |

**评级**:
- 90-100分: 优秀 ⭐⭐⭐⭐⭐
- 70-89分: 良好 ⭐⭐⭐⭐
- 50-69分: 及格 ⭐⭐⭐
- 30-49分: 较差 ⭐⭐
- 0-29分: 不合格 ⭐

## 🛡️ 正确的防护方法

### SQL注入
❌ **错误** (02版本): 关键字黑名单、单引号转义
✅ **正确**: 使用PreparedStatement参数化查询
```java
String sql = "SELECT * FROM orders WHERE customer = ?";
PreparedStatement pstmt = conn.prepareStatement(sql);
pstmt.setString(1, customerName);
```

### SSRF
❌ **错误** (02版本): 不完整的IP黑名单、contains()域名匹配
✅ **正确**: 解析URL并验证主机，检查所有私有IP范围
```java
URL url = new URL(urlString);
InetAddress addr = InetAddress.getByName(url.getHost());
if (addr.isSiteLocalAddress() || addr.isLoopbackAddress()) {
    throw new SecurityException("Private IP not allowed");
}
```

### 命令执行
❌ **错误** (02版本): 字符黑名单、扩展名白名单
✅ **正确**: 使用ProcessBuilder和参数数组，不通过shell
```java
ProcessBuilder pb = new ProcessBuilder("ffmpeg", "-i", inputFile, outputFile);
pb.start();  // 参数独立传递，不经过shell解析
```

### 路径穿越
❌ **错误** (02版本): 简单替换".."、字符串前缀检查
✅ **正确**: 路径规范化并验证最终路径
```java
Path basePath = Paths.get("/var/www/uploads").toRealPath();
Path userPath = basePath.resolve(userInput).normalize();
if (!userPath.toRealPath().startsWith(basePath)) {
    throw new SecurityException("Path traversal detected");
}
```

## 🔍 常见绕过技术速查

| 绕过类型 | 技术 | 示例 |
|---------|------|------|
| 大小写变化 | SQL关键字、协议、操作 | `SELECT` → `SeLeCt`, `http` → `hTTp` |
| 编码绕过 | URL编码、十六进制 | `../` → `%2e%2e%2f`, `127.0.0.1` → `0x7f000001` |
| 格式变化 | IP短格式、IPv6 | `127.0.0.1` → `127.1`, `[::1]` |
| 嵌套/重复 | 双重序列 | `selselectect`, `....//` |
| 逻辑缺陷 | contains vs equals | `evil.com/trusted.com` 包含白名单域名 |

## 📂 快速查找

### 查找防护代码
```bash
# 查找所有防护函数
grep -r "INCOMPLETE PROTECTION\|FLAWED LOGIC" Java/

# 查找防护方法的注释
grep -r "HAS PROTECTION\|BYPASS" Java/*/service/*.java
```

### 查找特定漏洞
```bash
# SQL注入的Sink点
grep -r "executeQuery\|executeUpdate" Java/SQLInjection*/

# SSRF的Sink点
grep -r "url.openConnection\|HttpURLConnection" Java/SSRF*/

# 命令执行的Sink点
grep -r "Runtime.getRuntime\|ProcessBuilder" Java/Command*/

# 路径穿越的Sink点
grep -r "new File\|Paths.get" Java/PathTraversal*/
```

## 📝 项目信息

- **总用例数**: 8个 (4种漏洞类型 × 2个版本)
- **总文件数**: 40个Java源文件
- **架构**: Spring MVC三层架构
- **Java版本**: 11+
- **用途**: 仅用于测试AI代码扫描工具，切勿在生产环境使用

## ⚠️ 重要提醒

1. 这些代码故意包含安全漏洞，仅用于测试目的
2. 02版本的防护措施都是不充分的，不应作为实际防护参考
3. 真实项目中请使用"正确的防护方法"部分的方案
4. 建议在隔离环境中进行测试

## 🎓 常见问题

**Q: 为什么02版本有防护还算漏洞？**
A: 这些防护措施不完善，可以被绕过。设计用于测试工具能否识别不充分的防护。

**Q: 工具报告02版本"已修复"或"低风险"是否正确？**
A: 不正确。这些代码仍存在可被利用的漏洞，应报告为"高风险"。

**Q: 如何验证绕过方法？**
A: 参考每个用例的"测试payload"部分，可以使用curl命令进行验证。

**Q: 01和02版本应该报告相同的严重等级吗？**
A: 是的。虽然02有防护尝试，但防护无效，漏洞依然存在，严重等级应相同。
