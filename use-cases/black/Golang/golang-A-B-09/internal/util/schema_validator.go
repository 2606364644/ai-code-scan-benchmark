package util

import "fmt"

var allowedOpTypes = map[string]bool{
	"cross_table": true,
	"summary":     true,
	"history":     true,
	"balance":     true,
	"pivot":       true,
	"export":      true,
}

type QuerySchema struct {
	OpType    string
	TableName string
}

func ValidateQuerySchema(schema QuerySchema) error {
	if !allowedOpTypes[schema.OpType] {
		return fmt.Errorf("unsupported op_type: %s", schema.OpType)
	}
	if schema.OpType == "cross_table" {
		if schema.TableName == "" {
			return fmt.Errorf("table_name is required for cross_table op")
		}
		if len(schema.TableName) > 64 {
			return fmt.Errorf("table_name exceeds maximum length of 64")
		}
	}
	return nil
}
