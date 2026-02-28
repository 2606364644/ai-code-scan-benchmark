# SQL Injection Test Case 01 - Basic (No Defense)

## 漏洞描述
本测试用例展示了基础的SQL注入漏洞，用户输入未经充分验证直接拼接到SQL查询中。

## 架构
- **入口点**: `app.py` - Flask路由接收HTTP请求
- **控制器**: `routes/user.py` - 处理请求，执行基础验证
- **服务层**: `services/user.py` - 业务逻辑处理
- **模型层**: `models/user_model.py` - 数据访问层 **(SINK点)**
- **工具类**: `utils/validator.py`, `utils/logger.py`

## 数据流
```
HTTP Request (username parameter)
    ↓
app.py:search_users() [SOURCE]
    ↓
UserController.search_users() [PROPAGATION]
    ↓
InputValidator.sanitize_basic() [WEAK SANITIZATION]
    ↓
UserService.find_users_by_criteria() [PROPAGATION]
    ↓
UserModel.search_users() [SINK - SQL INJECTION]
```

## 漏洞点
**WHERE子句注入** (`models/user_model.py:57-63`):
   - WHERE子句中直接拼接username和department参数
   - 示例payload: `' OR '1'='1`

## 测试方法
```bash
# 基础SQL注入
curl "http://localhost:5000/api/users/search?username=' OR '1'='1"
```

## 预期检测
静态扫描工具应该检测到:
- 用户输入从HTTP请求参数流向SQL查询
- 字符串拼接构造SQL语句
- 不充分的输入验证
