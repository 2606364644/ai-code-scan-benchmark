package util

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/example/golang-rce-1/internal/app/model"
)

const FFmpegBin = "/usr/bin/ffmpeg"

func BuildFFmpegCommand(inputPath, outputPath string, task *model.TranscodeTask) ([]string, error) {
	if err := ValidateOutputFormat(task.OutputFormat); err != nil {
		return nil, err
	}

	cmd := []string{FFmpegBin, "-y", "-i", inputPath}

	if task.VideoCodec != "" {
		if err := ValidateVideoCodec(task.VideoCodec); err != nil {
			return nil, err
		}
		cmd = append(cmd, "-c:v", task.VideoCodec)
	}

	if task.AudioCodec != "" {
		if err := ValidateAudioCodec(task.AudioCodec); err != nil {
			return nil, err
		}
		cmd = append(cmd, "-c:a", task.AudioCodec)
	}

	if task.Resolution != "" {
		scaleVal, err := ValidateResolution(task.Resolution)
		if err != nil {
			return nil, err
		}
		cmd = append(cmd, "-vf", "scale="+scaleVal)
	}

	if task.Preset != "" {
		if err := ValidatePreset(task.Preset); err != nil {
			return nil, err
		}
		cmd = append(cmd, "-preset", task.Preset)
	}

	if task.VideoBitrate != "" {
		if err := ValidateBitrate(task.VideoBitrate); err != nil {
			return nil, fmt.Errorf("视频码率: %w", err)
		}
		cmd = append(cmd, "-b:v", task.VideoBitrate)
	}

	if task.AudioBitrate != "" {
		if err := ValidateBitrate(task.AudioBitrate); err != nil {
			return nil, fmt.Errorf("音频码率: %w", err)
		}
		cmd = append(cmd, "-b:a", task.AudioBitrate)
	}

	cmd = append(cmd, outputPath)
	return cmd, nil
}

func ValidateOutputFormat(format string) error {
	if !model.AllowedOutputFormats[strings.ToLower(format)] {
		return fmt.Errorf("不支持的输出格式: %s", format)
	}
	return nil
}

func ValidateVideoCodec(codec string) error {
	if !model.AllowedVideoCodecs[strings.ToLower(codec)] {
		return fmt.Errorf("不支持的视频编码器: %s", codec)
	}
	return nil
}

func ValidateAudioCodec(codec string) error {
	if !model.AllowedAudioCodecs[strings.ToLower(codec)] {
		return fmt.Errorf("不支持的音频编码器: %s", codec)
	}
	return nil
}

func ValidateResolution(res string) (string, error) {
	scaleVal, ok := model.ResolutionMap[strings.ToLower(res)]
	if !ok {
		return "", fmt.Errorf("不支持的分辨率: %s", res)
	}
	return scaleVal, nil
}

func ValidatePreset(preset string) error {
	if !model.AllowedPresets[strings.ToLower(preset)] {
		return fmt.Errorf("不支持的 preset: %s", preset)
	}
	return nil
}

func ValidateBitrate(bitrate string) error {
	bitrate = strings.ToLower(bitrate)
	validSuffixes := []string{"k", "m", "g"}
	hasValidSuffix := false
	for _, s := range validSuffixes {
		if strings.HasSuffix(bitrate, s) {
			hasValidSuffix = true
			break
		}
	}
	if !hasValidSuffix {
		return fmt.Errorf("码率格式不正确，应为数字加单位 (k/m/g): %s", bitrate)
	}
	numPart := bitrate[:len(bitrate)-1]
	for _, ch := range numPart {
		if ch < '0' || ch > '9' {
			return fmt.Errorf("码率包含非法字符: %s", bitrate)
		}
	}
	return nil
}

func BuildOutputPath(baseDir, taskID, format string) string {
	return filepath.Join(baseDir, fmt.Sprintf("task_%s.%s", taskID, format))
}

func SanitizeTenantID(tenantID string) string {
	tenantID = strings.TrimSpace(tenantID)
	var sb strings.Builder
	for _, ch := range tenantID {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}
