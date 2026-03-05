package service

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/example/golang-rce-3/internal/app/model"
	"github.com/example/golang-rce-3/internal/app/repository"
	"github.com/example/golang-rce-3/internal/app/util"
)

type ArchiveService struct {
	jobRepo    *repository.ArchiveJobRepository
	fileRepo   *repository.ArchiveFileRepository
	outputDir  string
}

func NewArchiveService(jobRepo *repository.ArchiveJobRepository, fileRepo *repository.ArchiveFileRepository, outputDir string) *ArchiveService {
	return &ArchiveService{
		jobRepo:   jobRepo,
		fileRepo:  fileRepo,
		outputDir: outputDir,
	}
}

func (s *ArchiveService) CreateJob(req *model.CreateArchiveRequest) (*model.ArchiveJob, error) {
	format := req.Format
	if format == "" {
		format = "zip"
	}
	if err := util.ValidateArchiveFormat(format); err != nil {
		return nil, err
	}

	cleanedNames, err := util.ValidateFileNames(req.FileNames)
	if err != nil {
		return nil, err
	}

	job := &model.ArchiveJob{
		TenantID:  util.SanitizeTenantID(req.TenantID),
		Name:      req.Name,
		Format:    format,
		SourceDir: req.SourceDir,
		FileCount: len(cleanedNames),
		Status:    model.ArchiveStatusPending,
	}

	if err := s.jobRepo.Create(job); err != nil {
		return nil, fmt.Errorf("创建归档任务失败: %w", err)
	}

	archiveFiles := make([]model.ArchiveFile, 0, len(cleanedNames))
	for _, name := range cleanedNames {
		archiveFiles = append(archiveFiles, model.ArchiveFile{
			JobID:    job.ID,
			FileName: name,
			FilePath: filepath.Join(req.SourceDir, name),
		})
	}
	s.fileRepo.BulkCreate(archiveFiles)

	return job, nil
}

func (s *ArchiveService) ExecuteJob(jobID uint) (*model.ArchiveJob, error) {
	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return nil, fmt.Errorf("归档任务不存在: %w", err)
	}

	files, err := s.fileRepo.FindByJobID(jobID)
	if err != nil {
		return nil, fmt.Errorf("获取文件列表失败: %w", err)
	}

	fileNames := make([]string, 0, len(files))
	for _, f := range files {
		fileNames = append(fileNames, f.FileName)
	}

	cleanedNames, err := util.ValidateFileNames(fileNames)
	if err != nil {
		job.Status = model.ArchiveStatusFailed
		job.ErrorMsg = err.Error()
		s.jobRepo.Update(job)
		return job, err
	}

	outputPath := util.BuildArchiveOutputPath(s.outputDir, fmt.Sprintf("%d", job.ID), job.Format)
	job.OutputPath = outputPath

	cmd, err := util.BuildArchiveCommand(job.SourceDir, outputPath, cleanedNames, job.Format)
	if err != nil {
		job.Status = model.ArchiveStatusFailed
		job.ErrorMsg = err.Error()
		s.jobRepo.Update(job)
		return job, err
	}

	job.Status = model.ArchiveStatusProcessing
	s.jobRepo.Update(job)

	if err := s.runCommand(cmd, job.SourceDir, 300); err != nil {
		job.Status = model.ArchiveStatusFailed
		job.ErrorMsg = err.Error()
		s.jobRepo.Update(job)
		return job, err
	}

	expires := time.Now().Add(time.Duration(model.ArchiveTTLSeconds) * time.Second)
	job.Status = model.ArchiveStatusReady
	job.ExpiresAt = &expires
	s.jobRepo.Update(job)
	return job, nil
}

func (s *ArchiveService) runCommand(cmdArgs []string, workDir string, timeoutSec int) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, cmdArgs[0], cmdArgs[1:]...)
	cmd.Dir = workDir

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("命令执行失败: %w, stderr: %s", err, stderr.String())
	}
	return nil
}

func (s *ArchiveService) GetJob(id uint) (*model.ArchiveJob, error) {
	return s.jobRepo.FindByID(id)
}

func (s *ArchiveService) ListJobs(tenantID string, limit, offset int) ([]model.ArchiveJob, error) {
	return s.jobRepo.FindByTenantID(tenantID, limit, offset)
}

func (s *ArchiveService) GetJobFiles(jobID uint) ([]model.ArchiveFile, error) {
	return s.fileRepo.FindByJobID(jobID)
}

func (s *ArchiveService) DeleteJob(id uint) error {
	s.fileRepo.DeleteByJobID(id)
	return s.jobRepo.Delete(id)
}
