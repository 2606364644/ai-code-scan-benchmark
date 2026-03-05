package service

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/example/golang-rce-1/internal/app/model"
	"github.com/example/golang-rce-1/internal/app/repository"
	"github.com/example/golang-rce-1/internal/app/util"
)

type TranscodeService struct {
	repo       *repository.TranscodeTaskRepository
	workDir    string
	outputDir  string
}

func NewTranscodeService(repo *repository.TranscodeTaskRepository, workDir, outputDir string) *TranscodeService {
	return &TranscodeService{
		repo:      repo,
		workDir:   workDir,
		outputDir: outputDir,
	}
}

func (s *TranscodeService) CreateTask(req *model.CreateTaskRequest) (*model.TranscodeTask, error) {
	if err := util.ValidateOutputFormat(req.OutputFormat); err != nil {
		return nil, err
	}
	if req.VideoCodec != "" {
		if err := util.ValidateVideoCodec(req.VideoCodec); err != nil {
			return nil, err
		}
	}
	if req.AudioCodec != "" {
		if err := util.ValidateAudioCodec(req.AudioCodec); err != nil {
			return nil, err
		}
	}
	if req.Resolution != "" {
		if _, err := util.ValidateResolution(req.Resolution); err != nil {
			return nil, err
		}
	}
	if req.Preset != "" {
		if err := util.ValidatePreset(req.Preset); err != nil {
			return nil, err
		}
	}

	task := &model.TranscodeTask{
		TenantID:     util.SanitizeTenantID(req.TenantID),
		InputPath:    req.InputPath,
		OutputFormat: strings.ToLower(req.OutputFormat),
		VideoCodec:   strings.ToLower(req.VideoCodec),
		AudioCodec:   strings.ToLower(req.AudioCodec),
		Resolution:   strings.ToLower(req.Resolution),
		Preset:       strings.ToLower(req.Preset),
		VideoBitrate: req.VideoBitrate,
		AudioBitrate: req.AudioBitrate,
		Status:       model.TaskStatusPending,
	}

	if err := s.repo.Create(task); err != nil {
		return nil, fmt.Errorf("创建任务失败: %w", err)
	}
	return task, nil
}

func (s *TranscodeService) ExecuteTask(taskID uint) (*model.TranscodeTask, error) {
	task, err := s.repo.FindByID(taskID)
	if err != nil {
		return nil, fmt.Errorf("任务不存在: %w", err)
	}

	outputPath := filepath.Join(s.outputDir, fmt.Sprintf("task_%d.%s", task.ID, task.OutputFormat))
	task.OutputPath = outputPath

	cmd, err := util.BuildFFmpegCommand(task.InputPath, outputPath, task)
	if err != nil {
		task.Status = model.TaskStatusFailed
		task.ErrorMsg = err.Error()
		s.repo.Update(task)
		return task, err
	}

	now := time.Now()
	task.Status = model.TaskStatusRunning
	task.StartedAt = &now
	s.repo.Update(task)

	err = s.runCommand(cmd, s.workDir, model.DefaultTimeout)
	if err != nil {
		task.Status = model.TaskStatusFailed
		task.ErrorMsg = err.Error()
		s.repo.Update(task)
		return task, err
	}

	finished := time.Now()
	task.Status = model.TaskStatusDone
	task.FinishedAt = &finished
	task.Progress = 100
	s.repo.Update(task)
	return task, nil
}

func (s *TranscodeService) runCommand(cmdArgs []string, workDir string, timeoutSec int) error {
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

func (s *TranscodeService) GetTask(id uint) (*model.TranscodeTask, error) {
	return s.repo.FindByID(id)
}

func (s *TranscodeService) ListTasks(tenantID string, limit, offset int) ([]model.TranscodeTask, error) {
	return s.repo.FindByTenantID(tenantID, limit, offset)
}

func (s *TranscodeService) CancelTask(id uint) error {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if task.Status != model.TaskStatusPending && task.Status != model.TaskStatusRunning {
		return fmt.Errorf("任务状态 %s 不可取消", task.Status)
	}
	return s.repo.UpdateStatus(id, model.TaskStatusCancelled)
}

func (s *TranscodeService) DeleteTask(id uint) error {
	return s.repo.Delete(id)
}
