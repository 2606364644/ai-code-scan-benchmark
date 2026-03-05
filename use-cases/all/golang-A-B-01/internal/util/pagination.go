package util

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
	Pages    int `json:"pages"`
}

type PageParams struct {
	Page     int
	PageSize int
}

func NormalizePageParams(page, pageSize int) PageParams {
	if page <= 0 {
		page = DefaultPage
	}
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	return PageParams{Page: page, PageSize: pageSize}
}

func (p PageParams) Offset() int {
	return (p.Page - 1) * p.PageSize
}

func BuildPagination(page, pageSize, total int) Pagination {
	params := NormalizePageParams(page, pageSize)
	pages := total / params.PageSize
	if total%params.PageSize != 0 {
		pages++
	}
	return Pagination{
		Page:     params.Page,
		PageSize: params.PageSize,
		Total:    total,
		Pages:    pages,
	}
}
