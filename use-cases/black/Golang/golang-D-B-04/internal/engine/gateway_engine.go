package engine

import (
	"fmt"
	"reflect"

	"apigateway04d/internal/client"
	"apigateway04d/internal/util"
)

type GatewayEngine struct {
	registry map[string]interface{}
}

func NewGatewayEngine(forwarder *client.Forwarder) *GatewayEngine {
	return &GatewayEngine{
		registry: map[string]interface{}{
			"forwarder": forwarder,
		},
	}
}

func (e *GatewayEngine) Invoke(module, method, value string) (interface{}, error) {
	mod, ok := e.registry[module]
	if !ok {
		return nil, fmt.Errorf("unknown module: %s", module)
	}

	if method == "RequestWithValidation" {
		if !util.ValidateTargetURLSafe(value) {
			return nil, fmt.Errorf("URL not in allowed list")
		}
	}

	m := reflect.ValueOf(mod).MethodByName(method)
	if !m.IsValid() {
		return nil, fmt.Errorf("method not found: %s", method)
	}
	results := m.Call([]reflect.Value{reflect.ValueOf(value)})
	if len(results) != 2 {
		return nil, fmt.Errorf("unexpected result count: %d", len(results))
	}
	if !results[1].IsNil() {
		return nil, results[1].Interface().(error)
	}
	return results[0].Interface(), nil
}
