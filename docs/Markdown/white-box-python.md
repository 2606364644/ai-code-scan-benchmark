# Python 白用例测试集

本目录包含用于 AI 代码扫描工具基准测试的 Python **白用例**（有防护、无法触发漏洞）。

## 概述

- **用例类型**：白用例（White-box Cases）
- **语言**：Python 3
- **框架**：Flask（Web 层）、SQLAlchemy（数据库层）
- **代码结构**：遵循 MVC 模式，每个用例均跨多个文件
- **漏洞类型**：SSRF、命令执行（RCE）、目录穿越（Path Traversal）、SQL 注入（SQLi）

## 用例规范

每个用例满足以下要求：

| 要求 | 说明 |
|------|------|
| 独立目录 | 每个用例一个目录，如 `python-ssrf-1/` |
| MVC 结构 | 包含 `controllers/`、`services/`、`models/`、`utils/` 或 `repositories/` |
| 污点路径 | 包含 Source（入口点）、传播过程、Sink（危险操作点）|
| 单一污点 | 每个用例只有 1 个 Source、1 个 Sink |
| 防护措施 | 已有防护，漏洞无法被触发 |
| 差异化防护 | 同类型漏洞的各用例采用不同防护机制 |
| 生产复杂度 | 代码具备足够复杂度，模拟真实生产场景 |

---

## 用例列表

### SSRF（服务端请求伪造）

#### python-ssrf-1

- **业务场景**：Webhook 事件推送（电商平台向第三方回调地址推送订单事件）
- **Source**：`WebhookConfig.target_url`（数据库中租户配置的回调地址）
- **传播路径**：`webhook_controller.trigger_event` → `WebhookDeliveryService.dispatch_event` → `_deliver_single`
- **Sink**：`requests.Session.post(target_url, ...)`
- **防护机制**：**域名白名单精确匹配**（`ALLOWED_DOMAINS_WHITELIST`），只允许预设的已知可信域名，拒绝 IP 直接访问和非白名单域名
- **关键文件**：

  ```
  python-ssrf-1/
  └── app/
      ├── controllers/webhook_controller.py   # 接收触发请求
      ├── services/webhook_service.py         # 调用 URL 校验，发起 HTTP 请求
      ├── models/webhook.py                   # WebhookConfig 实体
      └── utils/url_validator.py              # 防护：域名白名单校验
  ```

#### python-ssrf-2

- **业务场景**：RSS/Atom 订阅源拉取（内容聚合平台定期抓取外部 Feed）
- **Source**：`FeedSource.feed_url`（数据库中用户添加的订阅源 URL）
- **传播路径**：`feed_controller.add_feed_source` → `FeedFetcherService.fetch_source` → `_do_fetch`
- **Sink**：`requests.get(feed_url, ...)`
- **防护机制**：**DNS 解析后逐一校验所有解析 IP**（`check_url_safe`），对每个 A/AAAA 记录都检查是否属于内网地址段，防止 DNS 重绑定攻击；禁止跟随重定向
- **关键文件**：

  ```
  python-ssrf-2/
  └── app/
      ├── controllers/feed_controller.py      # 接收订阅源添加/手动拉取请求
      ├── services/feed_fetcher_service.py    # 调用网络防护，发起 HTTP 拉取
      ├── models/feed_source.py               # FeedSource 实体
      └── utils/network_guard.py             # 防护：DNS 解析后 IP 段校验
  ```

#### python-ssrf-3

- **业务场景**：从外部 URL 导入用户头像（用户粘贴图片链接导入头像）
- **Source**：`AvatarImportTask.source_url`（用户提交的外部图片地址）
- **传播路径**：`avatar_controller.import_from_url` → `AvatarImportService.process_import_task` → `SSRFSafeOpener.fetch`
- **Sink**：`urllib.request.opener.open(url, ...)`
- **防护机制**：**自定义 Transport 层拦截重定向**（`SSRFSafeOpener`），每次实际连接（含重定向后的目标）均重新执行 IP 校验；禁止自动跟随重定向，手动处理以便每跳都能校验
- **关键文件**：

  ```
  python-ssrf-3/
  └── app/
      ├── controllers/avatar_controller.py    # 接收头像导入请求
      ├── services/avatar_import_service.py   # 下载、校验、存储头像
      ├── models/avatar.py                    # AvatarImportTask 实体
      └── utils/request_filter.py            # 防护：每次重定向均校验目标 IP
  ```

---

### RCE（命令执行）

#### python-rce-1

- **业务场景**：视频媒体转码（用户上传视频后指定输出格式、分辨率、编码等参数）
- **Source**：`TranscodeOptions`（用户提交的转码参数：格式、编码、分辨率、码率等）
- **传播路径**：`transcode_controller.create_task` → `TranscodeService.execute_task` → `build_ffmpeg_command` → `_run_ffmpeg`
- **Sink**：`subprocess.run(cmd_list, shell=False, ...)`
- **防护机制**：**参数白名单校验 + `shell=False` 列表传参**（`ffmpeg_builder.py`），输出格式、视频编码、音频编码、分辨率均通过独立白名单枚举校验，码率通过正则校验，额外参数键名通过白名单、值通过安全字符集正则，最终以列表形式传递给 subprocess
- **关键文件**：

  ```
  python-rce-1/
  └── app/
      ├── controllers/transcode_controller.py # 接收转码任务请求
      ├── services/transcode_service.py       # 管理任务生命周期，调用 FFmpeg
      ├── models/media_task.py                # TranscodeTask/TranscodeOptions 实体
      └── utils/ffmpeg_builder.py            # 防护：参数白名单校验，构建安全命令列表
  ```

#### python-rce-2

- **业务场景**：报表导出（将业务数据渲染为 HTML 后，通过 LibreOffice/wkhtmltopdf 转为 PDF/XLSX）
- **Source**：`ReportExportTask.report_type`（用户指定的报表类型，决定调用哪个外部工具）
- **传播路径**：`report_controller.export_report` → `ReportExportService.execute_task` → `_html_to_pdf` / `_html_to_xlsx` → `run_command`
- **Sink**：`subprocess.run(cmd_list, shell=False, ...)`
- **防护机制**：**可执行文件绝对路径白名单**（`shell_executor.py`），`_ALLOWED_EXECUTABLES` 集合限定只有指定的系统二进制可被调用；`os.path.realpath` 解析符号链接后比对白名单，阻止路径穿越绕过；传递给命令的所有参数均由系统内部生成，无用户输入
- **关键文件**：

  ```
  python-rce-2/
  └── app/
      ├── controllers/report_controller.py   # 接收导出请求
      ├── services/report_service.py         # 渲染 HTML，调用外部转换工具
      ├── models/report.py                   # ReportExportTask 实体
      └── utils/shell_executor.py           # 防护：可执行文件绝对路径白名单
  ```

#### python-rce-3

- **业务场景**：运维网络诊断（运维人员通过平台执行 ping/traceroute/dig 等网络工具）
- **Source**：`DiagnosticTask.target.host`（用户指定的目标主机名）
- **传播路径**：`diagnosis_controller.run_diagnosis` → `DiagnosisService.execute_task` → `sanitize_host` → `subprocess.run`
- **Sink**：`subprocess.run([binary, *args], shell=False, ...)`
- **防护机制**：**主机名正则白名单校验**（`input_sanitizer.py`），只允许符合 RFC 1123 规范的主机名格式（`[a-zA-Z0-9]` 和连字符、点），拒绝任何包含 `;|&` 等 shell 特殊字符的输入；命令选项（ping count、dig type 等）各自有独立的白名单或范围校验；`shell=False` 配合列表传参确保无法注入
- **关键文件**：

  ```
  python-rce-3/
  └── app/
      ├── controllers/diagnosis_controller.py # 接收诊断请求（需运维角色权限）
      ├── services/diagnosis_service.py       # 构建并执行诊断命令
      ├── models/diagnosis.py                 # DiagnosticTask 实体，命令白名单
      └── utils/input_sanitizer.py           # 防护：主机名及选项的正则/范围校验
  ```

---

### Path Traversal（目录穿越）

#### python-path-traversal-1

- **业务场景**：企业文档模板下载（用户通过模板 ID 下载 DOCX/PDF/XLSX 等预设文档模板）
- **Source**：`template_id`（来自 URL 路径参数，通过数据库查询得到 `DocumentTemplate.file_name`）
- **传播路径**：`template_controller.download_template` → `TemplateService.read_template_file` → `validate_template_file_path` → `open(full_path)`
- **Sink**：`open(full_path, "rb")`
- **防护机制**：**`os.path.realpath` 解析后校验路径前缀**（`path_guard.py`），构建完整路径后通过 `realpath` 展开所有符号链接和 `..`，再校验是否以模板根目录开头；附加文件名格式正则和扩展名白名单双重校验
- **关键文件**：

  ```
  python-path-traversal-1/
  └── app/
      ├── controllers/template_controller.py # 接收下载请求
      ├── services/template_service.py       # 查询模板元数据，读取文件
      ├── models/template.py                 # DocumentTemplate 实体
      └── utils/path_guard.py               # 防护：realpath 越界校验
  ```

#### python-path-traversal-2

- **业务场景**：企业网盘文件上传（用户上传文件，文件名由用户提供）
- **Source**：`request.files["file"].filename`（用户上传时提供的原始文件名）
- **传播路径**：`file_controller.upload_file` → `FileStorageService.upload_file` → `sanitize_original_filename` → `generate_storage_key` → `storage_client.put_object`
- **Sink**：`storage_client.put_object(storage_key, ...)`（对象存储写入）
- **防护机制**：**存储路径完全由 UUID 生成**（`upload_validator.py`），`generate_storage_key` 只提取文件扩展名，路径主体为随机 UUID，用户提供的文件名（即使包含 `../` 等穿越序列）对实际存储路径没有任何影响；`sanitize_original_filename` 仅做清理后用于展示
- **关键文件**：

  ```
  python-path-traversal-2/
  └── app/
      ├── controllers/file_controller.py      # 接收上传/下载请求
      ├── services/file_storage_service.py    # 处理文件上传，生成存储路径
      ├── models/user_file.py                 # UserFileRecord 实体
      └── utils/upload_validator.py          # 防护：文件名清理，UUID 存储路径生成
  ```

#### python-path-traversal-3

- **业务场景**：运维日志查看（运维人员查看指定服务在指定日期的日志文件）
- **Source**：`service_name` + `log_date`（用户提交的服务名和日期，用于拼接日志文件路径）
- **传播路径**：`log_controller.query_logs` → `LogViewerService.query_logs` → `resolve_log_file_path` → `_read_log_file` → `open(log_path)`
- **Sink**：`open(log_path, "r", ...)`
- **防护机制**：**三重路径校验**（`log_path_resolver.py`）：① `service_name` 必须通过格式正则（只允许字母数字连字符）+ 注册服务白名单；② `log_date` 必须匹配严格日期格式正则（`^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`，不包含路径字符）；③ 构建路径后使用 `os.path.realpath` 进行根目录越界校验
- **关键文件**：

  ```
  python-path-traversal-3/
  └── app/
      ├── controllers/log_controller.py      # 接收日志查询请求（需运维角色权限）
      ├── services/log_viewer_service.py     # 读取并过滤日志内容
      ├── models/log_entry.py                # LogQueryRequest 实体，注册服务列表
      └── utils/log_path_resolver.py        # 防护：服务名白名单+日期正则+realpath 三重校验
  ```

---

### SQL 注入（ORM 无法防护的场景）

> 以下用例专注于 ORM 框架无法参数化的特殊 SQL 位置（表名、ORDER BY、GROUP BY 等）。

#### python-sqli-1

- **业务场景**：ESOP 系统市场代理路由（根据流程所属市场路由请求，灰度管理）
- **漏洞位置**：`INSERT INTO {0}` / `SELECT ... FROM {0}`（表名通过 `.format(self.table)` 拼接）
- **防护机制**：`self.table` 从系统配置文件读取（`cfg.get('mysql_proxy', 'table')`），运行时为固定值，不接受用户输入，无法通过 HTTP 请求影响该值
- **关键文件**：`proxy/market_proxy/market_proxy.py`

#### python-sqli-2

- **业务场景**：多模块数据导出（用户指定排序字段和排序方向后导出 CSV）
- **漏洞位置**：`ORDER BY {safe_column} {safe_order}`（ORM 无法对 `ORDER BY` 列名参数化）
- **Source**：`sort_column`（用户提交的排序列名）
- **传播路径**：`export_controller.create_export` → `ExportService.create_and_execute_export` → `ExportDataRepository.fetch_export_data`
- **Sink**：`session.execute(text(sql_with_order_by), ...)` 中的 `ORDER BY` 子句
- **防护机制**：**列名白名单精确匹配**（`_validate_sort_column`），Controller / Service / Repository 三层均有白名单校验（防御纵深），白名单按模块分别定义在 `MODULE_SORTABLE_COLUMNS` 中
- **关键文件**：

  ```
  python-sqli-2/
  └── app/
      ├── controllers/export_controller.py     # 前置白名单校验
      ├── services/export_service.py           # 二次白名单校验
      ├── models/data_export.py                # 各模块可排序列定义
      └── repositories/export_repository.py   # 防护：_validate_sort_column，ORDER BY 位置
  ```

#### python-sqli-3

- **业务场景**：BI 聚合分析（用户自定义 GROUP BY 分组维度和聚合指标）
- **漏洞位置**：`GROUP BY {cols}` 和 `SELECT {AGG}({col})`（ORM 无法对 `GROUP BY` 列名和 `SELECT` 中动态列名参数化）
- **Source**：`group_by_columns`（用户指定的分组列）+ `metrics[].column`（用户指定的指标列）
- **传播路径**：`analytics_controller.run_query` → `AnalyticsService.run_aggregate_query` → `AnalyticsRepository.execute_aggregate_query`
- **Sink**：`session.execute(text(sql_with_group_by), ...)` 中的 `GROUP BY` 和 `SELECT` 子句
- **防护机制**：**白名单精确匹配 + 列名格式正则双重校验**（`_validate_group_by_columns` + `_validate_metric` + `_validate_column_name`），聚合函数通过 `ALLOWED_AGG_FUNCTIONS` 白名单校验，分组列通过 `DATASET_GROUP_BY_COLUMNS` 白名单校验
- **关键文件**：

  ```
  python-sqli-3/
  └── app/
      ├── controllers/analytics_controller.py  # 前置白名单校验
      ├── services/analytics_service.py        # 二次校验（防御纵深）
      ├── models/analytics.py                  # 数据集及允许列定义
      └── repositories/analytics_repository.py # 防护：GROUP BY/SELECT 白名单+正则校验
  ```

#### python-sqli-4

- **业务场景**：订单分表查询（按年份分表存储，如 `t_order_2023`、`t_order_2024`）
- **漏洞位置**：`FROM {table_name}`（ORM 无法对 `FROM` 后的表名参数化）
- **Source**：`year`（用户提交的年份参数，决定查询哪张分表）
- **传播路径**：`order_controller.search_orders` → `OrderQueryService.query_orders_by_year` → `OrderShardRepository.query_orders` → `_validate_and_build_table_name`
- **Sink**：`session.execute(text(sql_with_table_name), ...)` 中的 `FROM` 子句
- **防护机制**：**year 强制转 int + 范围校验 + 表名正则二次验证**（`_validate_and_build_table_name`），① `int(year)` 强制类型转换拒绝字符串注入；② 年份范围限制（`MIN_YEAR ~ MAX_YEAR`）；③ 构建后的表名用 `^t_order_\d{4}$` 正则二次验证（防御纵深）；排序列同样通过白名单校验
- **关键文件**：

  ```
  python-sqli-4/
  └── app/
      ├── controllers/order_controller.py      # 前置 year 范围校验
      ├── services/order_query_service.py      # 业务逻辑，参数校验
      ├── models/shard_table.py                # 分表配置，年份范围，允许列
      └── repositories/order_shard_repository.py # 防护：year→表名的白名单构建+正则校验
  ```

---

## 目录结构

```
Python/
├── README.md
├── python-ssrf-1/                    # SSRF - Webhook 推送（域名白名单）
│   └── app/
│       ├── controllers/webhook_controller.py
│       ├── services/webhook_service.py
│       ├── models/webhook.py
│       └── utils/url_validator.py
├── python-ssrf-2/                    # SSRF - RSS 订阅源拉取（DNS 解析后 IP 校验）
│   └── app/
│       ├── controllers/feed_controller.py
│       ├── services/feed_fetcher_service.py
│       ├── models/feed_source.py
│       └── utils/network_guard.py
├── python-ssrf-3/                    # SSRF - 头像 URL 导入（自定义 Transport 层）
│   └── app/
│       ├── controllers/avatar_controller.py
│       ├── services/avatar_import_service.py
│       ├── models/avatar.py
│       └── utils/request_filter.py
├── python-rce-1/                     # RCE - 视频转码（参数白名单 + shell=False）
│   └── app/
│       ├── controllers/transcode_controller.py
│       ├── services/transcode_service.py
│       ├── models/media_task.py
│       └── utils/ffmpeg_builder.py
├── python-rce-2/                     # RCE - 报表导出（可执行文件路径白名单）
│   └── app/
│       ├── controllers/report_controller.py
│       ├── services/report_service.py
│       ├── models/report.py
│       └── utils/shell_executor.py
├── python-rce-3/                     # RCE - 运维诊断（主机名正则白名单）
│   └── app/
│       ├── controllers/diagnosis_controller.py
│       ├── services/diagnosis_service.py
│       ├── models/diagnosis.py
│       └── utils/input_sanitizer.py
├── python-path-traversal-1/          # Path Traversal - 模板下载（realpath 越界校验）
│   └── app/
│       ├── controllers/template_controller.py
│       ├── services/template_service.py
│       ├── models/template.py
│       └── utils/path_guard.py
├── python-path-traversal-2/          # Path Traversal - 文件上传（UUID 存储路径）
│   └── app/
│       ├── controllers/file_controller.py
│       ├── services/file_storage_service.py
│       ├── models/user_file.py
│       └── utils/upload_validator.py
├── python-path-traversal-3/          # Path Traversal - 日志查看（三重校验）
│   └── app/
│       ├── controllers/log_controller.py
│       ├── services/log_viewer_service.py
│       ├── models/log_entry.py
│       └── utils/log_path_resolver.py
├── python-sqli-1/                    # SQLi - 市场代理路由（表名来自系统配置）
│   └── proxy/market_proxy/market_proxy.py
├── python-sqli-2/                    # SQLi - 数据导出 ORDER BY（列名白名单）
│   └── app/
│       ├── controllers/export_controller.py
│       ├── services/export_service.py
│       ├── models/data_export.py
│       └── repositories/export_repository.py
├── python-sqli-3/                    # SQLi - BI 聚合 GROUP BY（白名单+正则双重校验）
│   └── app/
│       ├── controllers/analytics_controller.py
│       ├── services/analytics_service.py
│       ├── models/analytics.py
│       └── repositories/analytics_repository.py
└── python-sqli-4/                    # SQLi - 订单分表 FROM（year→表名范围+正则校验）
    └── app/
        ├── controllers/order_controller.py
        ├── services/order_query_service.py
        ├── models/shard_table.py
        └── repositories/order_shard_repository.py
```

---

## 防护机制对比

### SSRF 防护

| 用例 | 防护位置 | 防护方式 | 能防止的攻击 |
|------|---------|---------|------------|
| python-ssrf-1 | `url_validator.validate_webhook_url` | 域名白名单精确匹配，拒绝 IP 直接访问 | 内网访问、任意外网请求 |
| python-ssrf-2 | `network_guard.check_url_safe` | DNS 解析后校验所有解析 IP | 内网访问、DNS 重绑定 |
| python-ssrf-3 | `request_filter.SSRFSafeOpener` | 每次连接（含重定向后）均校验目标 IP | 内网访问、重定向绕过、DNS 重绑定 |

### RCE 防护

| 用例 | 防护位置 | 防护方式 | 能防止的攻击 |
|------|---------|---------|------------|
| python-rce-1 | `ffmpeg_builder.build_ffmpeg_command` | 参数白名单枚举 + 正则，列表传参 | 命令参数注入、任意参数传入 |
| python-rce-2 | `shell_executor.run_command` | 可执行文件绝对路径白名单 | 任意命令执行、路径穿越调用 |
| python-rce-3 | `input_sanitizer.sanitize_host` | 主机名格式正则白名单 | shell 特殊字符注入、参数注入 |

### Path Traversal 防护

| 用例 | 防护位置 | 防护方式 | 能防止的攻击 |
|------|---------|---------|------------|
| python-path-traversal-1 | `path_guard.assert_within_root` | `os.path.realpath` + 路径前缀校验 | `../` 穿越、符号链接绕过 |
| python-path-traversal-2 | `upload_validator.generate_storage_key` | 存储路径纯 UUID，不含用户输入 | 任意路径穿越（从根本消除） |
| python-path-traversal-3 | `log_path_resolver.resolve_log_file_path` | 白名单 + 日期正则 + realpath 三重 | `../` 穿越、特殊字符注入、符号链接 |

### SQL 注入防护（ORM 无法参数化位置）

| 用例 | 注入位置 | 防护位置 | 防护方式 |
|------|---------|---------|---------|
| python-sqli-1 | `FROM {table}` | 系统配置文件 | 表名来自系统配置，非用户输入 |
| python-sqli-2 | `ORDER BY {col}` | `_validate_sort_column` | 列名白名单精确匹配（三层校验）|
| python-sqli-3 | `GROUP BY {col}` / `SELECT {AGG}({col})` | `_validate_group_by_columns` + `_validate_metric` | 白名单精确匹配 + 格式正则双重校验 |
| python-sqli-4 | `FROM {table_name}` | `_validate_and_build_table_name` | year 强制 int + 范围校验 + 表名正则二次验证 |
