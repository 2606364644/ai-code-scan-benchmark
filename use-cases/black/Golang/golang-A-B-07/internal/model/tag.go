package model

type Tag struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Category  string `json:"category"`
	ParentID  int64  `json:"parent_id"`
	SortOrder int    `json:"sort_order"`
}

type Category struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type TagCreateRequest struct {
	Name     string `json:"name" binding:"required"`
	Slug     string `json:"slug" binding:"required"`
	Category string `json:"category"`
	ParentID int64  `json:"parent_id"`
}

type TagListResponse struct {
	Tags  []Tag `json:"tags"`
	Total int   `json:"total"`
}

type TagTreeNode struct {
	Tag
	Children []TagTreeNode `json:"children,omitempty"`
}
