package service

import (
	"errors"
	"regexp"
	"sqlinjection08/internal/repository"
	"strings"
)

type ExportService struct {
	exportRepo *repository.ExportRepository
}

func NewExportService(exportRepo *repository.ExportRepository) *ExportService {
	return &ExportService{exportRepo: exportRepo}
}

// validFieldPattern validates that a field name contains only safe characters
// FLAW: character-set validation does not prevent access to sensitive columns
// BYPASS: "password", "secret_token", "ssn" all match ^[a-zA-Z_][a-zA-Z0-9_]*$
var validFieldPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// validateFields splits the fields string and validates each field's character set
// FLAW: this only ensures characters are alphanumeric/underscore, NOT that the fields are intended for export
func validateFields(fields string) (string, error) {
	fieldList := strings.Split(fields, ",")
	if len(fieldList) == 0 {
		return "", errors.New("no fields specified")
	}

	var validatedFields []string
	for _, field := range fieldList {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		// BYPASSABLE CHECK: validates character set only, not semantic safety
		// "password", "secret_token" pass this regex
		if !validFieldPattern.MatchString(field) {
			return "", errors.New("invalid field name: " + field + " (only alphanumeric and underscore allowed)")
		}
		validatedFields = append(validatedFields, field)
	}

	if len(validatedFields) == 0 {
		return "", errors.New("no valid fields specified")
	}

	return strings.Join(validatedFields, ","), nil
}

// ExportRecords validates field names by character set before passing to repository
// PROPAGATION: character validation passes but sensitive column names are still accessible
func (es *ExportService) ExportRecords(fields string) ([]map[string]interface{}, error) {
	// BYPASSABLE VALIDATION: character set check allows sensitive field names
	validatedFields, err := validateFields(fields)
	if err != nil {
		return nil, err
	}

	// validated fields (which may include sensitive columns) passed to repository
	return es.exportRepo.ExportRecords(validatedFields)
}
