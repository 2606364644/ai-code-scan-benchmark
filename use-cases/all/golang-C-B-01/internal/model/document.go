package model

type FileReadRequest struct {

	FilePath string `json:"file_path" binding:"required"`

	Encoding string `json:"encoding"`
}

type FileWriteRequest struct {

	FilePath string `json:"file_path" binding:"required"`

	Content string `json:"content" binding:"required"`

	Append bool `json:"append"`
}

type FileDeleteRequest struct {

	FilePath string `json:"file_path" binding:"required"`
}

type FileListRequest struct {

	DirectoryPath string `json:"directory_path" binding:"required"`

	Pattern string `json:"pattern"`

	Recursive bool `json:"recursive"`
}

type FileResponse struct {
	Success  bool     `json:"success"`
	Message  string   `json:"message,omitempty"`
	Content  string   `json:"content,omitempty"`
	Files    []string `json:"files,omitempty"`
	FileInfo FileInfo `json:"file_info,omitempty"`
	Error    string   `json:"error,omitempty"`
}

type FileInfo struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	IsDir   bool   `json:"is_dir"`
	ModTime string `json:"mod_time"`
}
