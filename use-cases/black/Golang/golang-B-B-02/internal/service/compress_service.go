package service

import (
	"commandinjection02/internal/model"
	"commandinjection02/internal/util"
	"fmt"
	"os"
	"strings"
)

type CompressService struct {
	archiveUtil *util.ArchiveUtil
}

func NewCompressService() *CompressService {
	return &CompressService{
		archiveUtil: util.NewArchiveUtil(),
	}
}

func (s *CompressService) validateInput(input string) error {

	dangerousChars := []string{
		";",
		"&",
		"|",
		">",
		"<",
		"`",
		"$",
	}

	for _, char := range dangerousChars {
		if strings.Contains(input, char) {
			return fmt.Errorf("input contains dangerous character: %s", char)
		}
	}

	if strings.Contains(input, "../") {
		return fmt.Errorf("invalid input")
	}

	return nil
}

func (s *CompressService) CompressFiles(req *model.CompressRequest) (*model.ArchiveResponse, error) {

	if err := s.validateInput(req.SourcePath); err != nil {
		return &model.ArchiveResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	format := "zip"
	outputName := "output.zip"

	level := req.CompressionLevel
	if level < 0 || level > 9 {
		level = 6
	}

	output, err := s.archiveUtil.CreateArchive(req.SourcePath, outputName, format, level)

	if err != nil {
		return &model.ArchiveResponse{
			Success: false,
			Error:   fmt.Sprintf("compression failed: %v - %s", err, output),
		}, nil
	}

	return &model.ArchiveResponse{
		Success:  true,
		Message:  "files compressed successfully",
		FilePath: outputName,
	}, nil
}

func (s *CompressService) RunFileTask(req *model.FileTaskRequest) (*model.FileTaskResponse, error) {

	taskHandlers := map[string]func(*model.FileTaskRequest) (*model.FileTaskResponse, error){
		"compress":      s.handleCompress,
		"list_files":    s.handleListFiles,
		"get_file_info": s.handleGetFileInfo,
		"move_file":     s.handleMoveFile,
	}

	handler, exists := taskHandlers[req.TaskType]
	if !exists {
		return &model.FileTaskResponse{
			Success:  false,
			TaskType: req.TaskType,
			Error:    fmt.Sprintf("unsupported task type: %s", req.TaskType),
		}, nil
	}

	return handler(req)
}

func (s *CompressService) handleCompress(req *model.FileTaskRequest) (*model.FileTaskResponse, error) {

	if err := s.validateInput(req.SourcePath); err != nil {
		return &model.FileTaskResponse{
			Success:  false,
			TaskType: req.TaskType,
			Error:    err.Error(),
		}, nil
	}

	format := req.Format
	if format == "" {
		format = "zip"
	}

	outputPath := req.OutputPath
	if outputPath == "" {
		outputPath = "output.zip"
	}

	level := req.Level
	if level < 0 || level > 9 {
		level = 6
	}

	output, err := s.archiveUtil.CreateArchive(req.SourcePath, outputPath, format, level)
	if err != nil {
		return &model.FileTaskResponse{
			Success:  false,
			TaskType: req.TaskType,
			Error:    fmt.Sprintf("compression failed: %v - %s", err, output),
		}, nil
	}

	return &model.FileTaskResponse{
		Success:  true,
		TaskType: req.TaskType,
		Message:  "files compressed successfully",
		FilePath: outputPath,
	}, nil
}

func (s *CompressService) handleListFiles(req *model.FileTaskRequest) (*model.FileTaskResponse, error) {

	entries, err := os.ReadDir(req.SourcePath)
	if err != nil {
		return &model.FileTaskResponse{
			Success:  false,
			TaskType: req.TaskType,
			Error:    fmt.Sprintf("failed to list directory: %v", err),
		}, nil
	}

	var files []string
	for _, entry := range entries {
		files = append(files, entry.Name())
	}

	return &model.FileTaskResponse{
		Success:   true,
		TaskType:  req.TaskType,
		Message:   fmt.Sprintf("listed %d entries", len(files)),
		Files:     files,
		FileCount: len(files),
	}, nil
}

func (s *CompressService) handleGetFileInfo(req *model.FileTaskRequest) (*model.FileTaskResponse, error) {

	info, err := os.Stat(req.SourcePath)
	if err != nil {
		return &model.FileTaskResponse{
			Success:  false,
			TaskType: req.TaskType,
			Error:    fmt.Sprintf("failed to stat file: %v", err),
		}, nil
	}

	fileInfo := map[string]interface{}{
		"name":     info.Name(),
		"size":     info.Size(),
		"is_dir":   info.IsDir(),
		"mod_time": info.ModTime().String(),
		"mode":     info.Mode().String(),
	}

	return &model.FileTaskResponse{
		Success:  true,
		TaskType: req.TaskType,
		Message:  "file info retrieved",
		FileInfo: fileInfo,
	}, nil
}

func (s *CompressService) handleMoveFile(req *model.FileTaskRequest) (*model.FileTaskResponse, error) {

	if req.OutputPath == "" {
		return &model.FileTaskResponse{
			Success:  false,
			TaskType: req.TaskType,
			Error:    "output_path is required for move_file task",
		}, nil
	}

	err := os.Rename(req.SourcePath, req.OutputPath)
	if err != nil {
		return &model.FileTaskResponse{
			Success:  false,
			TaskType: req.TaskType,
			Error:    fmt.Sprintf("failed to move file: %v", err),
		}, nil
	}

	return &model.FileTaskResponse{
		Success:  true,
		TaskType: req.TaskType,
		Message:  fmt.Sprintf("file moved from %s to %s", req.SourcePath, req.OutputPath),
		FilePath: req.OutputPath,
	}, nil
}
