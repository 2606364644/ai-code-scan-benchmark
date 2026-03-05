package service

import (
	"fmt"

	"github.com/example/golang-rce-1/internal/app/model"
	"github.com/example/golang-rce-1/internal/app/repository"
	"github.com/example/golang-rce-1/internal/app/util"
)

type MediaProcessFunc func(refID uint) error

type MediaDispatchService struct {
	jobRepo            *repository.MediaJobRepository
	transcodeProcessor *TranscodeService
	thumbnailProcessor *ThumbnailService
	batchProcessor     *BatchService
}

func NewMediaDispatchService(
	jobRepo *repository.MediaJobRepository,
	transcodeProcessor *TranscodeService,
	thumbnailProcessor *ThumbnailService,
	batchProcessor *BatchService,
) *MediaDispatchService {
	return &MediaDispatchService{
		jobRepo:            jobRepo,
		transcodeProcessor: transcodeProcessor,
		thumbnailProcessor: thumbnailProcessor,
		batchProcessor:     batchProcessor,
	}
}

func (s *MediaDispatchService) Dispatch(req *model.DispatchRequest) error {
	if err := util.ValidateDispatchRequest(req.TaskType, "", ""); err != nil {
		return err
	}

	sanitizedTenantID := util.SanitizeTenantID(req.TenantID)

	job := &model.MediaJob{
		TenantID: sanitizedTenantID,
		TaskType: req.TaskType,
		RefID:    req.RefID,
		Priority: util.ValidatePriority(req.Priority),
		Status:   model.MediaJobStatusQueued,
	}
	if err := s.jobRepo.Create(job); err != nil {
		return fmt.Errorf("创建媒体任务记录失败: %w", err)
	}

	processorMap := map[string]MediaProcessFunc{
		"transcode": func(id uint) error { _, err := s.transcodeProcessor.ExecuteTask(id); return err },
		"thumbnail": s.thumbnailProcessor.Generate,
		"batch":     s.batchProcessor.Execute,
	}

	processor, ok := processorMap[req.TaskType]
	if !ok {
		job.Status = model.MediaJobStatusFailed
		job.ErrorMsg = "未知任务类型"
		s.jobRepo.Update(job)
		return fmt.Errorf("未找到处理器: %s", req.TaskType)
	}

	job.Status = model.MediaJobStatusRunning
	s.jobRepo.Update(job)

	if err := processor(req.RefID); err != nil {
		job.Status = model.MediaJobStatusFailed
		job.ErrorMsg = err.Error()
		s.jobRepo.Update(job)
		return fmt.Errorf("任务执行失败: %w", err)
	}

	job.Status = model.MediaJobStatusCompleted
	s.jobRepo.Update(job)
	return nil
}

func (s *MediaDispatchService) GetJobStatus(jobID uint) (*model.MediaJob, error) {
	return s.jobRepo.FindByID(jobID)
}

func (s *MediaDispatchService) ListJobs(tenantID string, limit, offset int) ([]model.MediaJob, error) {
	return s.jobRepo.FindByTenantID(util.SanitizeTenantID(tenantID), limit, offset)
}
