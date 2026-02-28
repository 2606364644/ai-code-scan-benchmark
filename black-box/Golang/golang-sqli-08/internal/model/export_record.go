package model

// ExportRecord represents a record in the export_records table
// The table also has sensitive columns: password, secret_token, ssn
// that are not intended for export but share the same table
type ExportRecord struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	Department   string `json:"department"`
	CreatedAt    string `json:"created_at"`
}

func (ExportRecord) TableName() string {
	return "export_records"
}

// ExportRequest represents the query parameters for the export endpoint
type ExportRequest struct {
	Fields string `form:"fields"`
}
