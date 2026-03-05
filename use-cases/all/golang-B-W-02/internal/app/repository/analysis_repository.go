package repository

import (
	"github.com/example/golang-rce-2/internal/app/model"
	"gorm.io/gorm"
)

type AnalysisTaskRepository struct {
	db *gorm.DB
}

func NewAnalysisTaskRepository(db *gorm.DB) *AnalysisTaskRepository {
	return &AnalysisTaskRepository{db: db}
}

func (r *AnalysisTaskRepository) Create(task *model.AnalysisTask) error {
	return r.db.Create(task).Error
}

func (r *AnalysisTaskRepository) FindByID(id uint) (*model.AnalysisTask, error) {
	var task model.AnalysisTask
	err := r.db.First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *AnalysisTaskRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.AnalysisTask, error) {
	var tasks []model.AnalysisTask
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&tasks).Error
	return tasks, err
}

func (r *AnalysisTaskRepository) FindByStatus(status string, limit int) ([]model.AnalysisTask, error) {
	var tasks []model.AnalysisTask
	err := r.db.Where("status = ?", status).Order("created_at ASC").Limit(limit).Find(&tasks).Error
	return tasks, err
}

func (r *AnalysisTaskRepository) Update(task *model.AnalysisTask) error {
	return r.db.Save(task).Error
}

func (r *AnalysisTaskRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&model.AnalysisTask{}).Where("id = ?", id).Update("status", status).Error
}

func (r *AnalysisTaskRepository) Delete(id uint) error {
	return r.db.Delete(&model.AnalysisTask{}, id).Error
}

func (r *AnalysisTaskRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.AnalysisTask{}).Where("tenant_id = ?", tenantID).Count(&count).Error
	return count, err
}

type AnalysisIssueRepository struct {
	db *gorm.DB
}

func NewAnalysisIssueRepository(db *gorm.DB) *AnalysisIssueRepository {
	return &AnalysisIssueRepository{db: db}
}

func (r *AnalysisIssueRepository) BulkCreate(issues []model.AnalysisIssue) error {
	if len(issues) == 0 {
		return nil
	}
	return r.db.CreateInBatches(issues, 100).Error
}

func (r *AnalysisIssueRepository) FindByTaskID(taskID uint, severity string, limit, offset int) ([]model.AnalysisIssue, error) {
	var issues []model.AnalysisIssue
	query := r.db.Where("task_id = ?", taskID)
	if severity != "" {
		query = query.Where("severity = ?", severity)
	}
	err := query.Order("severity, file_path, line").Limit(limit).Offset(offset).Find(&issues).Error
	return issues, err
}

func (r *AnalysisIssueRepository) CountByTaskID(taskID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.AnalysisIssue{}).Where("task_id = ?", taskID).Count(&count).Error
	return count, err
}

func (r *AnalysisIssueRepository) DeleteByTaskID(taskID uint) error {
	return r.db.Where("task_id = ?", taskID).Delete(&model.AnalysisIssue{}).Error
}
