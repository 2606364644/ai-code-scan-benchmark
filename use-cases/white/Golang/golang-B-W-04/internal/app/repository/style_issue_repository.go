package repository

import (
	"github.com/example/golang-rce-4/internal/app/model"
	"gorm.io/gorm"
)

type StyleIssueRepository struct {
	db *gorm.DB
}

func NewStyleIssueRepository(db *gorm.DB) *StyleIssueRepository {
	return &StyleIssueRepository{db: db}
}

func (r *StyleIssueRepository) BulkCreate(issues []model.StyleIssue) error {
	if len(issues) == 0 {
		return nil
	}
	return r.db.CreateInBatches(issues, 100).Error
}

func (r *StyleIssueRepository) FindByTaskID(taskID uint, severity string, limit, offset int) ([]model.StyleIssue, error) {
	var issues []model.StyleIssue
	query := r.db.Where("task_id = ?", taskID)
	if severity != "" {
		query = query.Where("severity = ?", severity)
	}
	err := query.Order("severity, file_path, line").Limit(limit).Offset(offset).Find(&issues).Error
	return issues, err
}

func (r *StyleIssueRepository) CountByTaskID(taskID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.StyleIssue{}).Where("task_id = ?", taskID).Count(&count).Error
	return count, err
}

func (r *StyleIssueRepository) CountBySeverity(taskID uint, severity string) (int64, error) {
	var count int64
	err := r.db.Model(&model.StyleIssue{}).Where("task_id = ? AND severity = ?", taskID, severity).Count(&count).Error
	return count, err
}

func (r *StyleIssueRepository) DeleteByTaskID(taskID uint) error {
	return r.db.Where("task_id = ?", taskID).Delete(&model.StyleIssue{}).Error
}
