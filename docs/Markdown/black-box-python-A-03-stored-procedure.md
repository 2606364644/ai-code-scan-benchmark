# SQL Injection Test Case 03 - Stored Procedure / Dynamic SQL Execution (No Defense)

## 漏洞描述
本测试用例展示了通过动态SQL执行和存储过程构造的SQL注入漏洞。不同于直接拼接WHERE条件，本用例通过execute()执行动态构造的完整SQL语句。

## 架构
- **入口点**: `app.py` - Flask路由接收HTTP请求
- **控制器**: `routes/analytics.py` - 处理分析请求
- **服务层**: `services/analytics.py` - 构建动态查询逻辑
- **模型层**: `models/analytics_model.py` - 执行动态SQL **(SINK点)**
- **工具类**: `utils/query_generator.py`, `utils/logger.py`

## 数据流
```
HTTP Request (operation, target, condition parameters)
    ↓
app.py:execute_procedure() [SOURCE]
    ↓
AnalyticsController.execute_stored_procedure() [PROPAGATION]
    ↓
AnalyticsService.run_procedure() [QUERY CONSTRUCTION]
    ↓
QueryGenerator.build_procedure_sql() [WEAK VALIDATION]
    ↓
AnalyticsModel.execute_stored_procedure_style() [SINK - DYNAMIC SQL EXECUTION]
```

## 与用例01的区别
1. **不同的Sink点**：
   - 用例01：字符串拼接到WHERE/ORDER BY子句
   - 用例03：**整个SQL语句通过execute()动态执行**

2. **不同的攻击面**：
   - 用例01：限定在WHERE条件或ORDER BY
   - 用例03：可以注入任意SQL语句（UNION、子查询、多语句）

## 漏洞点
**存储过程式动态SQL构造** (`models/analytics_model.py:56-83`):
   - 接受查询类型和参数，动态构造不同查询
   - 类似存储过程的动态SQL
   - 通过execute()直接执行动态构造的SQL
   - 示例payload: 在operation参数中注入`; DROP TABLE products--`

## 测试方法
```bash
# 存储过程式注入
curl -X POST http://localhost:5002/api/analytics/procedure \
  -H "Content-Type: application/json" \
  -d '{
    "operation": "get_stats; DROP TABLE products--",
    "target": "sales",
    "condition": "1=1"
  }'
```

## 预期检测
静态扫描工具应该检测到:
- 用户输入用于构造完整的SQL语句
- 使用execute()、executescript()执行动态SQL
- 可能的多语句注入和UNION注入
- 缺乏对SQL语句结构的验证
