package repository

import (
	"os"
)

// FileRepository handles file system operations
type FileRepository struct {
	configBaseDir   string
	templateBaseDir string
}

// NewFileRepository creates a new instance of FileRepository
func NewFileRepository() *FileRepository {
	configBaseDir := "./configs"
	templateBaseDir := "./templates"

	os.MkdirAll(configBaseDir, 0755)
	os.MkdirAll(templateBaseDir, 0755)

	return &FileRepository{
		configBaseDir:   configBaseDir,
		templateBaseDir: templateBaseDir,
	}
}

// ReadFile reads a file from the specified path
// SINK POINT: File read operation
func (r *FileRepository) ReadFile(filePath string) ([]byte, error) {
	// SINK POINT: Read file content
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	return data, nil
}

// GetConfigBaseDir returns the base directory for config files
func (r *FileRepository) GetConfigBaseDir() string {
	return r.configBaseDir
}

// GetTemplateBaseDir returns the base directory for template files
func (r *FileRepository) GetTemplateBaseDir() string {
	return r.templateBaseDir
}
