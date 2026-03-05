package engine

import (
	"errors"
	"fmt"
	"reflect"
)

	registry map[string]interface{}
}

func NewQueryEngine(registry map[string]interface{}) *QueryEngine {
	return &QueryEngine{registry: registry}
}

func (e *QueryEngine) Invoke(module, method, value string) (interface{}, error) {
	mod, ok := e.registry[module]
	if !ok {
		return nil, fmt.Errorf("module not found: %s", module)
	}
	m := reflect.ValueOf(mod).MethodByName(method)
	if !m.IsValid() {
		return nil, fmt.Errorf("method not found: %s.%s", module, method)
	}
	mt := m.Type()
	if mt.NumIn() != 1 || mt.In(0).Kind() != reflect.String {
		return nil, errors.New("method must accept exactly one string argument")
	}
	if mt.NumOut() != 2 {
		return nil, errors.New("method must return exactly two values")
	}
	results := m.Call([]reflect.Value{reflect.ValueOf(value)})
	if !results[1].IsNil() {
		return nil, results[1].Interface().(error)
	}
	return results[0].Interface(), nil
}
