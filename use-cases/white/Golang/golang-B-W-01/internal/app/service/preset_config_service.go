package service

import (
	"fmt"
	"strings"

	"github.com/example/golang-rce-1/internal/app/model"
	"github.com/example/golang-rce-1/internal/app/repository"
	"github.com/example/golang-rce-1/internal/app/util"
)

type PresetConfigService struct {
	repo *repository.PresetConfigRepository
}

func NewPresetConfigService(repo *repository.PresetConfigRepository) *PresetConfigService {
	return &PresetConfigService{repo: repo}
}

func (s *PresetConfigService) CreatePreset(req *model.CreatePresetRequest) (*model.PresetConfig, error) {
	if err := util.ValidatePresetConfig(req); err != nil {
		return nil, err
	}

	if !util.IsValidPresetName(req.Name) {
		return nil, fmt.Errorf("预设名称只允许字母、数字和下划线")
	}

	existing, err := s.repo.FindByName(req.Name)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("预设名称 %s 已存在", req.Name)
	}

	preset := &model.PresetConfig{
		Name:       req.Name,
		TenantID:   util.SanitizeTenantID(req.TenantID),
		VideoCodec: strings.ToLower(req.VideoCodec),
		AudioCodec: strings.ToLower(req.AudioCodec),
		Resolution: strings.ToLower(req.Resolution),
		Bitrate:    req.Bitrate,
		Status:     model.PresetConfigStatusActive,
	}

	if err := s.repo.Create(preset); err != nil {
		return nil, fmt.Errorf("创建预设失败: %w", err)
	}
	return preset, nil
}

func (s *PresetConfigService) GetPreset(id uint) (*model.PresetConfig, error) {
	preset, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("预设不存在: %w", err)
	}
	return preset, nil
}

func (s *PresetConfigService) ListPresets(tenantID string, limit, offset int) ([]model.PresetConfig, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.repo.FindByTenantID(tenantID, limit, offset)
}

func (s *PresetConfigService) ListActivePresets(tenantID string) ([]model.PresetConfig, error) {
	return s.repo.FindActiveByTenantID(tenantID)
}

func (s *PresetConfigService) UpdatePreset(id uint, req *model.UpdatePresetRequest) (*model.PresetConfig, error) {
	preset, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("预设不存在: %w", err)
	}

	if req.VideoCodec != "" {
		if err := util.ValidateVideoCodec(req.VideoCodec); err != nil {
			return nil, err
		}
		preset.VideoCodec = strings.ToLower(req.VideoCodec)
	}

	if req.AudioCodec != "" {
		if err := util.ValidateAudioCodec(req.AudioCodec); err != nil {
			return nil, err
		}
		preset.AudioCodec = strings.ToLower(req.AudioCodec)
	}

	if req.Resolution != "" {
		if _, err := util.ValidateResolution(req.Resolution); err != nil {
			return nil, err
		}
		preset.Resolution = strings.ToLower(req.Resolution)
	}

	if req.Bitrate != "" {
		if err := util.ValidateBitrate(req.Bitrate); err != nil {
			return nil, err
		}
		preset.Bitrate = req.Bitrate
	}

	if req.Status != "" {
		if req.Status != model.PresetConfigStatusActive && req.Status != model.PresetConfigStatusInactive {
			return nil, fmt.Errorf("无效的状态值: %s", req.Status)
		}
		preset.Status = req.Status
	}

	if err := s.repo.Update(preset); err != nil {
		return nil, fmt.Errorf("更新预设失败: %w", err)
	}
	return preset, nil
}

func (s *PresetConfigService) DeletePreset(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return fmt.Errorf("预设不存在: %w", err)
	}
	return s.repo.Delete(id)
}

func (s *PresetConfigService) GetPresetProfile(id uint) (*model.PresetProfile, error) {
	preset, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("预设不存在: %w", err)
	}

	profile := &model.PresetProfile{
		PresetConfig: *preset,
		Description:  buildPresetDescription(preset),
		MaxDuration:  model.MaxPresetDurationSeconds,
		MaxFileSize:  model.MaxPresetFileSizeBytes,
	}
	return profile, nil
}

func buildPresetDescription(preset *model.PresetConfig) string {
	parts := []string{}
	if preset.VideoCodec != "" {
		parts = append(parts, fmt.Sprintf("视频编码: %s", preset.VideoCodec))
	}
	if preset.AudioCodec != "" {
		parts = append(parts, fmt.Sprintf("音频编码: %s", preset.AudioCodec))
	}
	if preset.Resolution != "" {
		parts = append(parts, fmt.Sprintf("分辨率: %s", preset.Resolution))
	}
	if preset.Bitrate != "" {
		parts = append(parts, fmt.Sprintf("码率: %s", preset.Bitrate))
	}
	if len(parts) == 0 {
		return "默认预设配置"
	}
	return strings.Join(parts, ", ")
}
