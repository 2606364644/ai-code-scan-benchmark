package model

type ExportRecord struct {
	ID         int64  `json:"id"`
	OperatorID int64  `json:"operator_id"`
	ExportType string `json:"export_type"`
	Params     string `json:"params"`
	FilePath   string `json:"file_path"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
}

type ExportRequest struct {
	ExportType string `json:"export_type" binding:"required"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	TagID      int64  `json:"tag_id"`
	Format     string `json:"format"`
}

type ExportResponse struct {
	TaskID   string `json:"task_id"`
	Status   string `json:"status"`
	FilePath string `json:"file_path,omitempty"`
	Message  string `json:"message,omitempty"`
}
