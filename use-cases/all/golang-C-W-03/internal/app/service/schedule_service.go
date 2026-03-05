package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/example/golang-path-traversal-3/internal/app/model"
	"github.com/example/golang-path-traversal-3/internal/app/repository"
	"github.com/example/golang-path-traversal-3/internal/app/util"
)

type AuditScheduleService struct {
	scheduleRepo *repository.AuditScheduleRepository
	exportSvc    *LogExportService
}

func NewAuditScheduleService(
	scheduleRepo *repository.AuditScheduleRepository,
	exportSvc *LogExportService,
) *AuditScheduleService {
	return &AuditScheduleService{
		scheduleRepo: scheduleRepo,
		exportSvc:    exportSvc,
	}
}

func (s *AuditScheduleService) CreateSchedule(req *model.CreateScheduleRequest) (*model.AuditSchedule, error) {
	if err := util.ValidateScheduleLogDir(req.LogDir); err != nil {
		return nil, err
	}
	if err := util.ValidateScheduleInterval(req.Interval); err != nil {
		return nil, err
	}

	interval := strings.ToLower(req.Interval)
	if interval == "" {
		interval = model.ScheduleIntervalDaily
	}

	next := computeNextRunAt(interval)
	schedule := &model.AuditSchedule{
		TenantID:  util.SanitizeTenantID(req.TenantID),
		Name:      strings.TrimSpace(req.Name),
		LogDir:    req.LogDir,
		Interval:  interval,
		Status:    model.ScheduleStatusActive,
		NextRunAt: &next,
	}

	if err := s.scheduleRepo.Create(schedule); err != nil {
		return nil, fmt.Errorf("创建调度任务失败: %w", err)
	}
	return schedule, nil
}

func (s *AuditScheduleService) ListSchedules(tenantID string) ([]model.AuditSchedule, error) {
	return s.scheduleRepo.FindByTenantID(util.SanitizeTenantID(tenantID))
}

func (s *AuditScheduleService) RunDueSchedules() (int, error) {
	schedules, err := s.scheduleRepo.FindDueSchedules()
	if err != nil {
		return 0, fmt.Errorf("查询调度任务失败: %w", err)
	}

	count := 0
	for _, schedule := range schedules {
		schedule.Status = model.ScheduleStatusRunning
		s.scheduleRepo.Update(&schedule)

		files, listErr := s.exportSvc.ListLogFiles(schedule.LogDir)
		if listErr != nil {
			schedule.Status = model.ScheduleStatusActive
			s.scheduleRepo.Update(&schedule)
			continue
		}

		for _, fileName := range files {
			req := &model.CreateExportRequest{
				TenantID:    schedule.TenantID,
				LogFileName: fileName,
				LogDir:      schedule.LogDir,
			}
			s.exportSvc.CreateExportJob(req)
		}

		now := time.Now()
		next := computeNextRunAt(schedule.Interval)
		schedule.LastRunAt = &now
		schedule.NextRunAt = &next
		schedule.RunCount++
		schedule.Status = model.ScheduleStatusActive
		s.scheduleRepo.Update(&schedule)
		count++
	}
	return count, nil
}

func (s *AuditScheduleService) DeleteSchedule(id uint) error {
	return s.scheduleRepo.Delete(id)
}

func computeNextRunAt(interval string) time.Time {
	switch interval {
	case model.ScheduleIntervalWeekly:
		return time.Now().Add(7 * 24 * time.Hour)
	default:
		return time.Now().Add(24 * time.Hour)
	}
}
