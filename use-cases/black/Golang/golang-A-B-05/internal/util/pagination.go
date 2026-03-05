package util

type PageParams struct {
	Page int `form:"page"`
	Size int `form:"size"`
}

func NormalizePageParams(p *PageParams) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size < 1 || p.Size > 100 {
		p.Size = 20
	}
}

type Pagination struct {
	Page       int `json:"page"`
	Size       int `json:"size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func BuildPagination(page, size, total int) *Pagination {
	totalPages := total / size
	if total%size != 0 {
		totalPages++
	}
	return &Pagination{
		Page:       page,
		Size:       size,
		Total:      total,
		TotalPages: totalPages,
	}
}

func (p *PageParams) Offset() int {
	return (p.Page - 1) * p.Size
}
