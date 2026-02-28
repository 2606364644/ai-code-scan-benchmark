# AI代码扫描工具测试集

一个全面的、标准化的代码测试集，用于评估AI代码扫描工具检测常见安全漏洞的能力。

![Test Case](public/image-1.png)

## 🎯 项目目标

本项目旨在提供一个**标准化、真实、可重复**的测试环境，用于：

1. **评估AI代码扫描工具**的检测能力
2. **对比不同工具**的优劣
3. **推动工具改进**提供明确的基准

## 📂 项目结构

```
ai-code-scan-benchmark/
│
├── Python/                          # Python测试用例 (完成)
│   ├── python-sqli-01-basic/       # SQL注入 - 无防护
│   ├── python-sqli-02-orm-bypass/  # SQL注入 - ORM绕过
│   ├── python-ssrf-01-basic/       # SSRF - 无防护
│   ├── python-ssrf-02-blacklist/   # SSRF - 黑名单绕过
│   ├── python-command-01-basic/    # 命令注入 - 无防护
│   ├── python-command-02-filter/   # 命令注入 - 过滤绕过
│   ├── python-path-01-basic/       # 目录穿越 - 无防护
│   ├── python-path-02-validation/  # 目录穿越 - 验证绕过
│   ├── README.md                   # Python用例说明
│   ├── TESTING_GUIDE.md            # 测试指南
│   ├── ARCHITECTURE.md             # 架构说明
│   ├── SUMMARY.md                  # 总结文档
│   ├── requirements.txt            # 依赖包
│   └── start_all.py                # 快速启动脚本
│
├── Java/                            # Java测试用例 (待开发)
│   └── ...
│
├── Golang/                          # Go测试用例 (待开发)
│   └── ...
│
├── .claude/                         # Claude配置
├── .idea/                           # IDE配置
├── prompt.txt                       # 项目提示
└── README.md                        # 本文档
```

## ✨ 特性

### 🎪 完整的MVC架构

每个测试用例都采用标准的Model-View-Controller架构：

```
Source (HTTP请求)
  ↓
Controller (验证层)
  ↓
Service (业务逻辑)
  ↓
Model (数据访问 - Sink)
```

### 🔍 真实的污点传播

- **跨文件追踪**: 4-5层函数调用
- **多种传播方式**: 变量赋值、函数参数、返回值
- **上下文保持**: 污点贯穿数据流，保留完整传播过程

### 🛡️ 两种防护级别

1. **无防护（01类）**: 直接暴露的漏洞，所有工具都应检测
2. **防护不全（02类）**: 有防护但可绕过，测试工具的深度理解能力

### 📊 标准化评估

- 明确的评分标准
- 预期检测结果
- 详细的文档说明

## 🚀 快速开始

```bash
# 1. 克隆仓库
git clone https://github.com/your-org/ai-code-scan-benchmark.git
cd ai-code-scan-benchmark

# 2. 在另一个终端运行你的扫描工具
your-scanner --target ./Python

# 3. 对比结果
自动化对比结果，暂未实现
```

## 📊 评估标准

### 评分维度
暂定，先用于评估结果正确

## 📖 使用文档

### 单个测试用例

每个测试用例目录下都有详细的README.md，包含（尽量）：
- 漏洞描述
- 架构说明
- 数据流图
- 漏洞点标注（带行号）
- 测试方法
- 攻击Payload示例
- 预期检测结果

### 全部用例清单

将有excel表格记录所有用例，并打标（用例id/语言/漏洞类型/漏洞描述/漏洞文件/漏洞行号/漏洞函数名/漏洞函数上下文/数据流图mermaid/是否有防护/防护详情/...）
- 用例id：golang-command-injection-01
- 语言：golang
- 漏洞类型：命令注入
- 漏洞描述：
- 漏洞文件：internal/util/xx.go
- 漏洞行号：32
- 漏洞函数名：ExecuteWithTimeout
- 漏洞函数上下文：xx
- ...

## 🗺️ 路线图

### v1.0 (当前版本)
- ✅ 基础黑测试集（Golang/Python/PHP/Java）
- ✅ 4种主要漏洞类型（命令注入/目录穿越/SQL注入/SSRF）

### v1.1 (计划中)
- ⏳ 进阶黑测试集（有防护但防护不全）
- ⏳ 白测试集（覆盖工具误报用例）
- ⏳ 覆盖真实业务代码漏洞

### v2.0 (未来)
- ⏳ 更多语言测试集
- ⏳ 跨仓库/跨服务/传统分析引擎断流的测试集
- ⏳ 自动化评估脚本
- ⏳ 更多漏洞类型（模板注入/反序列化/...）
- ⏳ 在线评估平台（暂定）
---

**版本**: v1.0
**最后更新**: 2026-02-28
**维护者**: 应用安全小分队 cyberchen、brightli、lukehu、evangan

如果这个项目对你有帮助，请给我们一个 ⭐️ Star！
