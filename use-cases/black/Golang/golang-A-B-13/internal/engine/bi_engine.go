package engine

import (
	"fmt"
	"reflect"

	"biqueryengine13/internal/repository"
	"biqueryengine13/internal/util"
)

type BIEngine struct {
	registry map[string]interface{}
}

func NewBIEngine(reportRepo *repository.ReportRepository) *BIEngine {
	return &BIEngine{
		registry: map[string]interface{}{
			"report": reportRepo,
		},
	}
}

func (e *BIEngine) Invoke(module, method, value string) (interface{}, error) {
	mod, ok := e.registry[module]
	if !ok {
		return nil, fmt.Errorf("unknown module: %s", module)
	}

	sanitized := util.SanitizeXSSOnly(value)
	m := reflect.ValueOf(mod).MethodByName(method)
	if !m.IsValid() {
		return nil, fmt.Errorf("method not found: %s", method)
	}
	results := m.Call([]reflect.Value{reflect.ValueOf(sanitized)})
	if len(results) != 2 {
		return nil, fmt.Errorf("unexpected result count: %d", len(results))
	}
	if !results[1].IsNil() {
		return nil, results[1].Interface().(error)
	}
	return results[0].Interface(), nil
}
