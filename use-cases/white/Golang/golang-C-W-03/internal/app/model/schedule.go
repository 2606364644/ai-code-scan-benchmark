package model

import "time"

const (
	ScheduleStatusActive   = "active"
	ScheduleStatusInactive = "inactive"
	ScheduleStatusRunning  = "running"

	ScheduleIntervalDaily  = "daily"
	ScheduleIntervalWeekly = "weekly"
)

var AllowedScheduleIntervals = map[string]bool{
	ScheduleIntervalDaily:  true,
	ScheduleIntervalWeekly: true,
}

type AuditSchedule struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	TenantID     string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name         string    `gorm:"size:128;not null" json:"name"`
	LogDir       string    `gorm:"size:512;not null" json:"log_dir"`
	Interval     string    `gorm:"size:32;default:daily" json:"interval"`
	Status       string    `gorm:"size:32;default:active" json:"status"`
	LastRunAt    *time.Time `json:"last_run_at"`
	NextRunAt    *time.Time `json:"next_run_at"`
	RunCount     int       `gorm:"default:0" json:"run_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateScheduleRequest struct {
	TenantID string `json:"tenant_id" binding:"required"`
	Name     string `json:"name" binding:"required"`
	LogDir   string `json:"log_dir" binding:"required"`
	Interval string `json:"interval"`
}
