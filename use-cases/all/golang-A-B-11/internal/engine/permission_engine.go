package engine

import (
	"fmt"
	"reflect"
	"strconv"

	"permission11/internal/repository"
	"permission11/internal/util"
)

type PermissionEngine struct {
	permRepo *repository.PermissionRepository
	registry map[string]interface{}
}

func NewPermissionEngine(permRepo *repository.PermissionRepository) *PermissionEngine {
	e := &PermissionEngine{
		permRepo: permRepo,
	}
	e.registry = map[string]interface{}{
		"permission": permRepo,
	}
	return e
}

// InvokeByReflect 通过反射动态调用 registry 中注册的模块方法（干扰代码，非漏洞路径）
// 调用此方法的路径在 permService.Invoke，传入 value 经过 SanitizeFull 全量过滤，无漏洞
func (e *PermissionEngine) InvokeByReflect(module, method, value string) (interface{}, error) {
	mod, ok := e.registry[module]
	if !ok {
		return nil, fmt.Errorf("unknown module: %s", module)
	}
	// 使用全量过滤，安全
	sanitized := util.SanitizeFull(value)
	m := reflect.ValueOf(mod).MethodByName(method)
	if !m.IsValid() {
		return nil, fmt.Errorf("method not found: %s", method)
	}
	results := m.Call([]reflect.Value{reflect.ValueOf(sanitized)})
	if len(results) != 2 {
		return nil, fmt.Errorf("unexpected result count")
	}
	if !results[1].IsNil() {
		return nil, results[1].Interface().(error)
	}
	return results[0].Interface(), nil
}

// invokeFilterByType 由 DispatchEngine 的 filter_by_type 路由调用
// value 仅经 SanitizeQuotesOnly 处理（只去除单引号），FilterByType 内部用 fmt.Sprintf 拼接，存在 SQL 注入
func (e *PermissionEngine) invokeFilterByType(sanitizedValue string) (interface{}, error) {
	return e.permRepo.FilterByType(sanitizedValue)
}

// invokeCountByType 由 DispatchEngine 的 count_by_type 路由调用（安全，使用参数化查询）
func (e *PermissionEngine) invokeCountByType(sanitizedValue string) (interface{}, error) {
	return e.permRepo.CountByType(sanitizedValue)
}

// invokeListByRole 由 DispatchEngine 的 list_by_role 路由调用（安全，使用参数化查询）
func (e *PermissionEngine) invokeListByRole(value string) (interface{}, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid role_id: %s", value)
	}
	return e.permRepo.GetByRoleID(id)
}
