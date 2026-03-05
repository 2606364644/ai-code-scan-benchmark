package util

import (
	"errors"

	"analytics05/internal/model"
)

type ReportSchemaConfig struct {
	AllowedOpTypes   []string
	RequiredFields   []string
	GroupFieldMaxLen int
}

var defaultReportSchema = &ReportSchemaConfig{
	AllowedOpTypes:   []string{"group", "total", "trend", "top", "pivot", "compare"},
	RequiredFields:   []string{"op_type"},
	GroupFieldMaxLen: 64,
}

func ValidateReportSchema(req *model.ReportRequest) error {
	if req.OpType == "" {
		return errors.New("op_type is required")
	}

	allowed := false
	for _, t := range defaultReportSchema.AllowedOpTypes {
		if req.OpType == t {
			allowed = true
			break
		}
	}
	if !allowed {
		return errors.New("op_type not allowed: " + req.OpType)
	}

	if req.OpType == "group" {
		if req.GroupField == "" {
			return errors.New("group_field is required for op_type=group")
		}
		if len(req.GroupField) > defaultReportSchema.GroupFieldMaxLen {
			return errors.New("group_field exceeds maximum length")
		}

	}

	return nil
}
