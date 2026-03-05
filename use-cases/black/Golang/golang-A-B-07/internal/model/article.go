package model

type Article struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Author    string `json:"author"`
	TagID     int64  `json:"tag_id"`
	Status    string `json:"status"`
	ViewCount int64  `json:"view_count"`
}

type TagQueryRequest struct {
	OpType   string `json:"op_type" binding:"required"`
	TagIDs   string `json:"tag_ids"`
	TagName  string `json:"tag_name"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	AuthorID int64  `json:"author_id"`
}

type TagQueryResponse struct {
	OpType   string    `json:"op_type"`
	Articles []Article `json:"articles,omitempty"`
	Total    int       `json:"total,omitempty"`
	Message  string    `json:"message,omitempty"`
}

type ArticleCreateRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	Author  string `json:"author" binding:"required"`
	TagID   int64  `json:"tag_id"`
}

type ArticleUpdateRequest struct {
	ID      int64  `json:"id" binding:"required"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Status  string `json:"status"`
}

type ArticleStatsResponse struct {
	TagID     int64  `json:"tag_id"`
	TagName   string `json:"tag_name"`
	Count     int    `json:"count"`
	ViewTotal int64  `json:"view_total"`
}
