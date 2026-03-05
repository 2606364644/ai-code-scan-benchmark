package service

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/example/golang-rce-1/internal/app/model"
	"github.com/example/golang-rce-1/internal/app/repository"
	"github.com/example/golang-rce-1/internal/app/util"
)

type ThumbnailService struct {
	repo      *repository.ThumbnailRepository
	outputDir string
}

func NewThumbnailService(repo *repository.ThumbnailRepository, outputDir string) *ThumbnailService {
	return &ThumbnailService{repo: repo, outputDir: outputDir}
}

func (s *ThumbnailService) Generate(taskID uint) error {
	task, err := s.repo.FindByID(taskID)
	if err != nil {
		return fmt.Errorf("缩略图任务不存在: %w", err)
	}

	preset := task.Preset
	if preset == "" {
		preset = model.DefaultThumbnailPreset
	}
	if err := util.ValidateThumbnailPreset(preset); err != nil {
		task.Status = model.ThumbnailStatusFailed
		task.ErrorMsg = err.Error()
		s.repo.Update(task)
		return err
	}

	outputPath := util.BuildThumbnailOutputPath(s.outputDir, fmt.Sprintf("%d", task.ID), preset)
	task.OutputPath = outputPath

	cmd, err := util.BuildThumbnailCommand(task.SourcePath, outputPath, preset, task.TimeOffset)
	if err != nil {
		task.Status = model.ThumbnailStatusFailed
		task.ErrorMsg = err.Error()
		s.repo.Update(task)
		return err
	}

	task.Status = model.ThumbnailStatusReady
	if runErr := s.runCommand(cmd, filepath.Dir(task.SourcePath), 60); runErr != nil {
		task.Status = model.ThumbnailStatusFailed
		task.ErrorMsg = runErr.Error()
		s.repo.Update(task)
		return runErr
	}

	s.repo.Update(task)
	return nil
}

func (s *ThumbnailService) CreateTask(req *model.CreateThumbnailRequest) (*model.ThumbnailTask, error) {
	preset := req.Preset
	if preset == "" {
		preset = model.DefaultThumbnailPreset
	}
	if err := util.ValidateThumbnailPreset(preset); err != nil {
		return nil, err
	}

	task := &model.ThumbnailTask{
		TenantID:   util.SanitizeTenantID(req.TenantID),
		SourcePath: req.SourcePath,
		Preset:     preset,
		TimeOffset: req.TimeOffset,
		Status:     model.ThumbnailStatusPending,
	}
	if err := s.repo.Create(task); err != nil {
		return nil, fmt.Errorf("创建缩略图任务失败: %w", err)
	}
	return task, nil
}

func (s *ThumbnailService) GetTask(id uint) (*model.ThumbnailTask, error) {
	return s.repo.FindByID(id)
}

func (s *ThumbnailService) ListTasks(tenantID string, limit, offset int) ([]model.ThumbnailTask, error) {
	return s.repo.FindByTenantID(tenantID, limit, offset)
}

func (s *ThumbnailService) runCommand(cmdArgs []string, workDir string, timeoutSec int) error {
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
