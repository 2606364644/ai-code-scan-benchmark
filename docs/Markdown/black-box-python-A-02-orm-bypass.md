# SQL Injection Test Case 02 - ORM Bypass (Partial Defense)

## 漏洞描述
本测试用例展示了在使用ORM框架时仍然存在的SQL注入风险。即使使用参数化查询，表名、列名、ORDER BY等位置仍然无法被参数化，必须使用字符串拼接。

## 架构
- **入口点**: `app.py` - Flask API端点
- **控制器**: `routes/report.py` - 包含部分防护（黑名单）
- **服务层**: `services/report.py` - 构建查询参数
- **模型层**: `models/report_model.py` - 使用SQLAlchemy ORM **(SINK点)**
- **工具类**: `utils/security_checker.py`, `utils/query_builder.py`

## 数据流
```
HTTP Request (table_name, sort_by parameters)
    ↓
app.py:generate_report() [SOURCE]
    ↓
ReportController.generate_dynamic_report() [PARTIAL DEFENSE]
    ↓
SecurityChecker.is_safe_identifier() [BYPASSABLE BLACKLIST]
    ↓
ReportService.build_report() [PROPAGATION]
    ↓
ReportModel.query_dynamic_table() [SINK - TABLE NAME INJECTION]
```

## 防护机制及绕过
1. **黑名单过滤** (`utils/security_checker.py:14-39`):
   - 过滤常见SQL关键字
   - **绕过**: 使用子查询、函数、case语句等

2. **表名白名单** (`routes/report.py:23-26`):
   - 限制可用表名
   - **问题**: 仍允许在ORDER BY和列名中注入

## 漏洞点
**ORDER BY注入** (`models/report_model.py:53-57`):
   - ORM无法参数化表名和ORDER BY子句
   - 即使有表名白名单，ORDER BY仍可注入
   - 示例payload: `id DESC, (SELECT CASE WHEN 1=1 THEN id ELSE 0 END)`

## 测试方法
```bash
# ORDER BY注入（绕过黑名单）
curl -X POST http://localhost:5001/api/reports/generate \
  -H "Content-Type: application/json" \
  -d '{
    "table_name": "sales",
    "sort_by": "id ASC, (SELECT CASE WHEN (SELECT COUNT(*) FROM sqlite_master) > 0 THEN amount ELSE id END)",
    "filters": {}
  }'
```

## 预期检测
静态扫描工具应该检测到:
- 用户输入用于构造表名、列名、ORDER BY子句
- 即使使用ORM，这些位置仍需字符串拼接
- 黑名单防护可被绕过
- 标识符验证不足以防止SQL注入
