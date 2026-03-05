package engine

import (
	"fmt"

	"permission11/internal/util"
)

// ActionHandler 是动作处理函数类型
type ActionHandler func(value string) (interface{}, error)

// DispatchEngine 基于 KV 路由表将 action 分发到对应处理函数
// 漏洞数据流：action 参数决定调用哪个 handler，value 经 SanitizeQuotesOnly 处理后
// 传入 FilterByType，该函数使用 fmt.Sprintf 拼接 SQL，仅过滤单引号无法防止 -- 注释注入
type DispatchEngine struct {
	routes map[string]ActionHandler
}

func NewDispatchEngine(permEngine *PermissionEngine) *DispatchEngine {
	d := &DispatchEngine{
		routes: make(map[string]ActionHandler),
	}

	// 路由分发表：根据 action 字段的值选择对应的处理函数
	d.routes["filter_by_type"] = func(value string) (interface{}, error) {
		// value 经 SanitizeQuotesOnly 处理，只去除单引号
		// 但 SQL 模板使用单引号包裹，且 -- 注释未被过滤，存在 SQL 注入
		sanitized := util.SanitizeQuotesOnly(value)
		return permEngine.invokeFilterByType(sanitized)
	}

	// 以下路由为正常业务，不触发漏洞
	d.routes["count_by_type"] = func(value string) (interface{}, error) {
		sanitized := util.SanitizeFull(value)
		return permEngine.invokeCountByType(sanitized)
	}
	d.routes["list_by_role"] = func(value string) (interface{}, error) {
		return permEngine.invokeListByRole(value)
	}

	return d
}

func (d *DispatchEngine) Dispatch(action, value string) (interface{}, error) {
	normalizedAction := util.NormalizeAction(action)
	handler, ok := d.routes[normalizedAction]
	if !ok {
		return nil, fmt.Errorf("unsupported action: %s", action)
	}
	return handler(value)
}

func (d *DispatchEngine) ListActions() []string {
	actions := make([]string, 0, len(d.routes))
	for k := range d.routes {
		actions = append(actions, k)
	}
	return actions
}
