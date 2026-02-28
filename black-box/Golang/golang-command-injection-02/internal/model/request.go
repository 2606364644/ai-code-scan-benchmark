package model

// CompressRequest represents a request to compress files or directories
type CompressRequest struct {
	// Source path to compress
	SourcePath string `json:"source_path" binding:"required"`

	// Output file name for the compressed archive
	OutputName string `json:"output_name" binding:"required"`

	// Archive format (zip, tar, tar.gz)
	Format string `json:"format" binding:"required"`

	// Compression level (0-9, where 9 is maximum)
	CompressionLevel int `json:"compression_level"`
}

// ExtractRequest represents a request to extract an archive
type ExtractRequest struct {
	// Archive file path to extract
	ArchivePath string `json:"archive_path" binding:"required"`

	// Destination directory
	DestinationPath string `json:"destination_path" binding:"required"`

	// Archive format (zip, tar, tar.gz)
	Format string `json:"format" binding:"required"`
}

// ArchiveListRequest represents a request to list archive contents
type ArchiveListRequest struct {
	// Archive file path
	ArchivePath string `json:"archive_path" binding:"required"`

	// Optional filter pattern
	Pattern string `json:"pattern"`
}

// ArchiveResponse represents the response from archive operations
type ArchiveResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	FilePath  string `json:"file_path,omitempty"`
	FileCount int    `json:"file_count,omitempty"`
	Error     string `json:"error,omitempty"`
}
