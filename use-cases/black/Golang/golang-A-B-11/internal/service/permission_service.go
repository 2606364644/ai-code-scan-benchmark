package service

import (
	"permission11/internal/engine"
	"permission11/internal/model"
)

type PermissionService struct {
	permEngine     *engine.PermissionEngine
	dispatchEngine *engine.DispatchEngine
}

func NewPermissionService(permEng *engine.PermissionEngine, dispatchEng *engine.DispatchEngine) *PermissionService {
	return &PermissionService{
		permEngine:     permEng,
		dispatchEngine: dispatchEng,
	}
}

// Invoke 通过反射机制动态调用模块方法（使用 SanitizeFull，安全，非漏洞路径）
func (s *PermissionService) Invoke(req *model.InvokeRequest) (*model.InvokeResponse, error) {
	data, err := s.permEngine.InvokeByReflect(req.Module, req.Method, req.Value)
	if err != nil {
		return nil, err
	}
	return &model.InvokeResponse{
		Success: true,
		Module:  req.Module,
		Method:  req.Method,
		Data:    data,
	}, nil
}

// Dispatch 通过 KV 路由表将 action 分发到对应处理函数（漏洞路径入口）
func (s *PermissionService) Dispatch(req *model.DispatchRequest) (*model.DispatchResponse, error) {
	data, err := s.dispatchEngine.Dispatch(req.Action, req.Value)
	if err != nil {
		return nil, err
	}
	return &model.DispatchResponse{
		Success: true,
		Action:  req.Action,
		Data:    data,
	}, nil
}

// ListAvailableActions 返回当前支持的 dispatch action 列表
func (s *PermissionService) ListAvailableActions() []string {
	return s.dispatchEngine.ListActions()
}
