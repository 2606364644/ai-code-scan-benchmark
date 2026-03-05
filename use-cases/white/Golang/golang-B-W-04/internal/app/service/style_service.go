package service

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/example/golang-rce-4/internal/app/model"
	"github.com/example/golang-rce-4/internal/app/repository"
	"github.com/example/golang-rce-4/internal/app/util"
)

type StyleService struct {
	taskRepo   *repository.AnalysisTaskRepository
	issueRepo  *repository.StyleIssueRepository
}

func NewStyleService(taskRepo *repository.AnalysisTaskRepository, issueRepo *repository.StyleIssueRepository) *StyleService {
	return &StyleService{taskRepo: taskRepo, issueRepo: issueRepo}
}

func (s *StyleService) RunStyleCheck(taskID uint) (int, error) {
	task, err := s.taskRepo.FindByID(taskID)
	if err != nil {
		return 0, fmt.Errorf("分析任务不存在: %w", err)
	}

	toolPath, err := util.GetStyleToolPath(task.Language)
	if err != nil {
		return 0, err
	}

	cmd, err := util.BuildStyleCheckCommand(toolPath, task.SourceDir, task.Language)
	if err != nil {
		return 0, err
	}

	output, _ := s.runStyleTool(cmd, task.SourceDir, 120)

	issues := util.ParseStyleOutput(output, taskID, task.TenantID)
	if len(issues) > 0 {
		s.issueRepo.BulkCreate(issues)
	}
	return len(issues), nil
}

func (s *StyleService) runStyleTool(cmdArgs []string, workDir string, timeoutSec int) (string, error) {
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

func (s *StyleService) GetStyleIssues(taskID uint, severity string, limit, offset int) ([]model.StyleIssue, error) {
	if severity != "" && !model.AllowedSeverityLevels[strings.ToLower(severity)] {
		return nil, fmt.Errorf("不支持的严重级别: %s", severity)
	}
	return s.issueRepo.FindByTaskID(taskID, severity, limit, offset)
}
