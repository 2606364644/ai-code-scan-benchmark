package model

type CompressRequest struct {

	SourcePath string `json:"source_path" binding:"required"`

	OutputName string `json:"output_name" binding:"required"`

	Format string `json:"format" binding:"required"`

	CompressionLevel int `json:"compression_level"`
}

type ExtractRequest struct {

	ArchivePath string `json:"archive_path" binding:"required"`

	DestinationPath string `json:"destination_path" binding:"required"`

	Format string `json:"format" binding:"required"`
}

type ArchiveListRequest struct {

	ArchivePath string `json:"archive_path" binding:"required"`

	Pattern string `json:"pattern"`
}

type ArchiveResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	FilePath  string `json:"file_path,omitempty"`
	FileCount int    `json:"file_count,omitempty"`
	Error     string `json:"error,omitempty"`
}

type FileTaskRequest struct {
	TaskType   string `json:"task_type" binding:"required"`
	SourcePath string `json:"source_path" binding:"required"`
	OutputPath string `json:"output_path"`
	Format     string `json:"format"`
	Level      int    `json:"level"`
}

type FileTaskResponse struct {
	Success   bool        `json:"success"`
	TaskType  string      `json:"task_type"`
	Message   string      `json:"message,omitempty"`
	FilePath  string      `json:"file_path,omitempty"`
	FileCount int         `json:"file_count,omitempty"`
	FileInfo  interface{} `json:"file_info,omitempty"`
	Files     []string    `json:"files,omitempty"`
	Error     string      `json:"error,omitempty"`
}
