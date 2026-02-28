package model

// FileReadRequest represents a request to read a file
type FileReadRequest struct {
	// File path to read
	FilePath string `json:"file_path" binding:"required"`

	// Optional encoding (utf-8, base64, etc.)
	Encoding string `json:"encoding"`
}

// FileWriteRequest represents a request to write a file
type FileWriteRequest struct {
	// File path to write
	FilePath string `json:"file_path" binding:"required"`

	// Content to write
	Content string `json:"content" binding:"required"`

	// Whether to append or overwrite
	Append bool `json:"append"`
}

// FileDeleteRequest represents a request to delete a file
type FileDeleteRequest struct {
	// File path to delete
	FilePath string `json:"file_path" binding:"required"`
}

// FileListRequest represents a request to list files in a directory
type FileListRequest struct {
	// Directory path to list
	DirectoryPath string `json:"directory_path" binding:"required"`

	// Optional file pattern filter
	Pattern string `json:"pattern"`

	// Whether to list recursively
	Recursive bool `json:"recursive"`
}

// FileResponse represents the response from file operations
type FileResponse struct {
	Success  bool     `json:"success"`
	Message  string   `json:"message,omitempty"`
	Content  string   `json:"content,omitempty"`
	Files    []string `json:"files,omitempty"`
	FileInfo FileInfo `json:"file_info,omitempty"`
	Error    string   `json:"error,omitempty"`
}

// FileInfo represents metadata about a file
type FileInfo struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	IsDir   bool   `json:"is_dir"`
	ModTime string `json:"mod_time"`
}
