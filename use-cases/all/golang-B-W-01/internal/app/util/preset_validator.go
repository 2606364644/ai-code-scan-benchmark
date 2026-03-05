package util

import (
	"fmt"
	"regexp"

	"github.com/example/golang-rce-1/internal/app/model"
)

var presetNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func ValidatePresetConfig(req *model.CreatePresetRequest) error {
	if req.VideoCodec != "" {
		if err := ValidateVideoCodec(req.VideoCodec); err != nil {
			return err
		}
	}

	if req.AudioCodec != "" {
		if err := ValidateAudioCodec(req.AudioCodec); err != nil {
			return err
		}
	}

	if req.Resolution != "" {
		if _, err := ValidateResolution(req.Resolution); err != nil {
			return err
		}
	}

	if req.Bitrate != "" {
		if err := ValidateBitrate(req.Bitrate); err != nil {
			return fmt.Errorf("预设码率: %w", err)
		}
	}

	return nil
}

func BuildPresetFFmpegArgs(preset *model.PresetConfig) ([]string, error) {
	args := []string{}

	if preset.VideoCodec != "" {
		if err := ValidateVideoCodec(preset.VideoCodec); err != nil {
			return nil, err
		}
		args = append(args, "-c:v", preset.VideoCodec)
	}

	if preset.AudioCodec != "" {
		if err := ValidateAudioCodec(preset.AudioCodec); err != nil {
			return nil, err
		}
		args = append(args, "-c:a", preset.AudioCodec)
	}

	if preset.Resolution != "" {
		scaleVal, err := ValidateResolution(preset.Resolution)
		if err != nil {
			return nil, err
		}
		args = append(args, "-vf", "scale="+scaleVal)
	}

	if preset.Bitrate != "" {
		if err := ValidateBitrate(preset.Bitrate); err != nil {
			return nil, fmt.Errorf("预设码率: %w", err)
		}
		args = append(args, "-b:v", preset.Bitrate)
	}

	return args, nil
}

func IsValidPresetName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	return presetNameRegex.MatchString(name)
}

func IsAllowedPresetName(name string) bool {
	return model.AllowedPresetNames[name]
}
