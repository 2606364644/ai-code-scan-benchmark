package service

import (
	"fmt"

	"github.com/example/golang-rce-1/internal/app/model"
	"github.com/example/golang-rce-1/internal/app/repository"
	"github.com/example/golang-rce-1/internal/app/util"
)

type BatchService struct {
	jobRepo        *repository.MediaJobRepository
	transcodeRepo  *repository.TranscodeTaskRepository
	thumbnailRepo  *repository.ThumbnailRepository
}

func NewBatchService(
	jobRepo *repository.MediaJobRepository,
	transcodeRepo *repository.TranscodeTaskRepository,
	thumbnailRepo *repository.ThumbnailRepository,
) *BatchService {
	return &BatchService{
		jobRepo:       jobRepo,
		transcodeRepo: transcodeRepo,
		thumbnailRepo: thumbnailRepo,
	}
}

func (s *BatchService) Execute(jobID uint) error {
	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return fmt.Errorf("批量任务不存在: %w", err)
	}

	pendingTasks, err := s.transcodeRepo.FindByStatus(model.TaskStatusPending, 10)
	if err != nil {
		return fmt.Errorf("获取待处理任务失败: %w", err)
	}

	successCount := 0
	for _, task := range pendingTasks {
		if err := s.transcodeRepo.UpdateStatus(task.ID, model.TaskStatusRunning); err != nil {
			continue
		}
		if err := s.transcodeRepo.UpdateStatus(task.ID, model.TaskStatusDone); err == nil {
			successCount++
		}
	}

	job.Status = model.MediaJobStatusCompleted
	s.jobRepo.Update(job)

	return nil
}

func (s *BatchService) GetBatchStats(tenantID string) (map[string]int64, error) {
	sanitized := util.SanitizeTenantID(tenantID)
	stats := make(map[string]int64)

	for _, status := range []string{model.TaskStatusPending, model.TaskStatusRunning, model.TaskStatusDone, model.TaskStatusFailed} {
		count, err := s.transcodeRepo.CountByStatus(sanitized, status)
		if err != nil {
			return nil, fmt.Errorf("统计任务数量失败: %w", err)
		}
		stats[status] = count
	}
	return stats, nil
}
