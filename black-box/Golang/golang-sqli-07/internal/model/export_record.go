package model

// ExportRecord represents a record in the export_records table
type ExportRecord struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	Department string `json:"department"`
	CreatedAt  string `json:"created_at"`
}

func (ExportRecord) TableName() string {
	return "export_records"
}

// ExportRequest represents the query parameters for the export endpoint
type ExportRequest struct {
	Fields string `form:"fields"`
}
