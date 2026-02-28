package model

// ConfigReadRequest represents a request to read a configuration file
type ConfigReadRequest struct {
	// Configuration file name (without path)
	ConfigName string `json:"config_name" binding:"required"`

	// Optional section to read
	Section string `json:"section"`
}

// ConfigWriteRequest represents a request to write a configuration file
type ConfigWriteRequest struct {
	// Configuration file name
	ConfigName string `json:"config_name" binding:"required"`

	// Content to write
	Content string `json:"content" binding:"required"`

	// Whether to backup before writing
	Backup bool `json:"backup"`
}

// ConfigListRequest represents a request to list configuration files
type ConfigListRequest struct {
	// Optional subdirectory within config directory
	SubDirectory string `json:"sub_directory"`

	// File extension filter
	Extension string `json:"extension"`
}

// TemplateReadRequest represents a request to read a template file
type TemplateReadRequest struct {
	// Template name
	TemplateName string `json:"template_name" binding:"required"`

	// Template category
	Category string `json:"category"`
}

// ConfigResponse represents the response from config operations
type ConfigResponse struct {
	Success  bool     `json:"success"`
	Message  string   `json:"message,omitempty"`
	Content  string   `json:"content,omitempty"`
	Files    []string `json:"files,omitempty"`
	FilePath string   `json:"file_path,omitempty"`
	Error    string   `json:"error,omitempty"`
}
