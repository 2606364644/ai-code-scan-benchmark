package service

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/example/golang-path-traversal-3/internal/app/model"
	"github.com/example/golang-path-traversal-3/internal/app/repository"
	"github.com/example/golang-path-traversal-3/internal/app/util"
)

type LogExportService struct {
	exportRepo  *repository.LogExportRepository
	fileInfoRepo *repository.LogFileInfoRepository
	outputDir   string
}

func NewLogExportService(exportRepo *repository.LogExportRepository, fileInfoRepo *repository.LogFileInfoRepository, outputDir string) *LogExportService {
	return &LogExportService{
		exportRepo:   exportRepo,
		fileInfoRepo: fileInfoRepo,
		outputDir:    outputDir,
	}
}

func (s *LogExportService) CreateExportJob(req *model.CreateExportRequest) (*model.LogExportJob, error) {
	if err := util.ValidateLogDir(req.LogDir); err != nil {
		return nil, err
	}
	if err := util.ValidateLogFileName(req.LogFileName); err != nil {
		return nil, err
	}

	resolvedPath, err := util.ResolveLogFilePath(req.LogDir, req.LogFileName)
	if err != nil {
		return nil, fmt.Errorf("日志文件路径解析失败: %w", err)
	}

	fi, statErr := os.Stat(resolvedPath)
	if statErr != nil {
		return nil, fmt.Errorf("日志文件不可访问: %w", statErr)
	}
	if fi.Size() > model.MaxLogFileSizeBytes {
		return nil, fmt.Errorf("日志文件超过大小限制")
	}

	job := &model.LogExportJob{
		TenantID:    util.SanitizeTenantID(req.TenantID),
		OperatorID:  req.OperatorID,
		LogFileName: req.LogFileName,
		LogDir:      req.LogDir,
		Status:      model.ExportStatusPending,
		FileSizeBytes: fi.Size(),
	}

	if err := s.exportRepo.Create(job); err != nil {
		return nil, fmt.Errorf("创建导出任务失败: %w", err)
	}
	return job, nil
}

func (s *LogExportService) ExecuteExport(jobID uint) (*model.LogExportJob, error) {
	job, err := s.exportRepo.FindByID(jobID)
	if err != nil {
		return nil, fmt.Errorf("导出任务不存在: %w", err)
	}

	resolvedPath, err := util.ResolveLogFilePath(job.LogDir, job.LogFileName)
	if err != nil {
		job.Status = model.ExportStatusFailed
		job.ErrorMsg = err.Error()
		s.exportRepo.Update(job)
		return job, err
	}

	outputPath := filepath.Join(s.outputDir, fmt.Sprintf("log_export_%d_%s", job.ID, job.LogFileName))
	job.OutputPath = outputPath
	job.Status = model.ExportStatusProcessing
	s.exportRepo.Update(job)

	if err := copyFile(resolvedPath, outputPath); err != nil {
		job.Status = model.ExportStatusFailed
		job.ErrorMsg = err.Error()
		s.exportRepo.Update(job)
		return job, err
	}

	expires := time.Now().Add(time.Duration(model.ExportTTLSeconds) * time.Second)
	job.Status = model.ExportStatusReady
	job.ExpiresAt = &expires
	s.exportRepo.Update(job)
	return job, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func (s *LogExportService) GetExportJob(id uint) (*model.LogExportJob, error) {
	return s.exportRepo.FindByID(id)
}

func (s *LogExportService) ListExportJobs(tenantID string, limit, offset int) ([]model.LogExportJob, error) {
	return s.exportRepo.FindByTenantID(tenantID, limit, offset)
}

func (s *LogExportService) DeleteExportJob(id uint) error {
	job, err := s.exportRepo.FindByID(id)
	if err != nil {
		return err
	}
	if job.OutputPath != "" {
		os.Remove(job.OutputPath)
	}
	return s.exportRepo.Delete(id)
}

func (s *LogExportService) ListLogFiles(logDir string) ([]string, error) {
	return util.ListLogFiles(logDir)
}

func (s *LogExportService) IndexLogFiles(tenantID, logDir string) (int, error) {
	if err := util.ValidateLogDir(logDir); err != nil {
		return 0, err
	}

	files, err := util.ListLogFiles(logDir)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, fileName := range files {
		fullPath := filepath.Join(logDir, fileName)
		fi, err := os.Stat(fullPath)
		if err != nil {
			continue
		}
		info := &model.LogFileInfo{
			TenantID:   util.SanitizeTenantID(tenantID),
			FileName:   fileName,
			LogDir:     logDir,
			SizeBytes:  fi.Size(),
			ModifiedAt: fi.ModTime(),
			IndexedAt:  time.Now(),
		}
		s.fileInfoRepo.Upsert(info)
		count++
	}
	return count, nil
}
