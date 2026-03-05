package util

import "fmt"

type PageInfo struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
	Pages    int `json:"pages"`
}

func NewPageInfo(page, pageSize, total int) PageInfo {
	pages := total / pageSize
	if total%pageSize != 0 {
		pages++
	}
	return PageInfo{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		Pages:    pages,
	}
}

func CalcOffset(page, pageSize int) int {
	if page < 1 {
		page = 1
	}
	return (page - 1) * pageSize
}

func BuildOrderClause(field, direction string) (string, error) {
	allowedFields := map[string]bool{
		"id": true, "title": true, "created_at": true, "view_count": true,
	}
	allowedDirs := map[string]bool{"ASC": true, "DESC": true}

	if !allowedFields[field] {
		return "", fmt.Errorf("invalid order field: %s", field)
	}
	if !allowedDirs[direction] {
		direction = "DESC"
	}
	return fmt.Sprintf("ORDER BY %s %s", field, direction), nil
}
