package service

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/example/golang-rce-2/internal/app/model"
	"github.com/example/golang-rce-2/internal/app/repository"
	"github.com/example/golang-rce-2/internal/app/util"
)

type AnalysisService struct {
	taskRepo   *repository.AnalysisTaskRepository
	issueRepo  *repository.AnalysisIssueRepository
	outputDir  string
	workBaseDir string
}

func NewAnalysisService(taskRepo *repository.AnalysisTaskRepository, issueRepo *repository.AnalysisIssueRepository, outputDir, workBaseDir string) *AnalysisService {
	return &AnalysisService{
		taskRepo:    taskRepo,
		issueRepo:   issueRepo,
		outputDir:   outputDir,
		workBaseDir: workBaseDir,
	}
}

func (s *AnalysisService) CreateTask(req *model.CreateAnalysisRequest) (*model.AnalysisTask, error) {
	if err := util.ValidateLanguage(req.Language); err != nil {
		return nil, err
	}
	if err := util.ValidateProjectName(req.ProjectName); err != nil {
		return nil, err
	}
	if err := util.ValidateSourceDir(req.SourceDir); err != nil {
		return nil, err
	}
	if err := util.ValidateConfigFilePath(req.ConfigFile); err != nil {
		return nil, err
	}

	task := &model.AnalysisTask{
		TenantID:    util.SanitizeTenantID(req.TenantID),
		ProjectName: req.ProjectName,
		Language:    strings.ToLower(req.Language),
		SourceDir:   filepath.Clean(req.SourceDir),
		ConfigFile:  req.ConfigFile,
		Status:      model.AnalysisStatusPending,
	}

	if err := s.taskRepo.Create(task); err != nil {
		return nil, fmt.Errorf("创建分析任务失败: %w", err)
	}
	return task, nil
}

func (s *AnalysisService) ExecuteTask(taskID uint) (*model.AnalysisTask, error) {
	task, err := s.taskRepo.FindByID(taskID)
	if err != nil {
		return nil, fmt.Errorf("任务不存在: %w", err)
	}

	toolPath, err := util.GetToolPath(task.Language)
	if err != nil {
		task.Status = model.AnalysisStatusFailed
		task.ErrorMsg = err.Error()
		s.taskRepo.Update(task)
		return task, err
	}

	cmd, err := util.BuildAnalysisCommand(toolPath, task.SourceDir, task.ConfigFile, task.Language)
	if err != nil {
		task.Status = model.AnalysisStatusFailed
		task.ErrorMsg = err.Error()
		s.taskRepo.Update(task)
		return task, err
	}

	now := time.Now()
	task.Status = model.AnalysisStatusRunning
	task.StartedAt = &now
	s.taskRepo.Update(task)

	output, runErr := s.runAnalysis(cmd, task.SourceDir, model.MaxAnalysisTimeout)

	finished := time.Now()
	task.FinishedAt = &finished

	if runErr != nil {
		task.Status = model.AnalysisStatusFailed
		task.ErrorMsg = runErr.Error()
		s.taskRepo.Update(task)
		return task, runErr
	}

	issues := parseToolOutput(output, taskID)
	if len(issues) > 0 {
		s.issueRepo.BulkCreate(issues)
	}
	task.IssueCount = len(issues)
	task.Status = model.AnalysisStatusDone
	s.taskRepo.Update(task)
	return task, nil
}

func (s *AnalysisService) runAnalysis(cmdArgs []string, workDir string, timeoutSec int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, cmdArgs[0], cmdArgs[1:]...)
	cmd.Dir = workDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	cmd.Run()
	return stdout.String() + stderr.String(), nil
}

func parseToolOutput(output string, taskID uint) []model.AnalysisIssue {
	var issues []model.AnalysisIssue
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		issues = append(issues, model.AnalysisIssue{
			TaskID:   taskID,
			Message:  line,
			Severity: "warning",
		})
	}
	return issues
}

func (s *AnalysisService) GetTask(id uint) (*model.AnalysisTask, error) {
	return s.taskRepo.FindByID(id)
}

func (s *AnalysisService) ListTasks(tenantID string, limit, offset int) ([]model.AnalysisTask, error) {
	return s.taskRepo.FindByTenantID(tenantID, limit, offset)
}

func (s *AnalysisService) GetIssues(taskID uint, severity string, limit, offset int) ([]model.AnalysisIssue, error) {
	if severity != "" && !model.AllowedSeverityLevels[severity] {
		return nil, fmt.Errorf("不支持的严重级别: %s", severity)
	}
	return s.issueRepo.FindByTaskID(taskID, severity, limit, offset)
}

func (s *AnalysisService) DeleteTask(id uint) error {
	s.issueRepo.DeleteByTaskID(id)
	return s.taskRepo.Delete(id)
}
