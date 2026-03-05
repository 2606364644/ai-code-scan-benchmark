package util

import (
	"fmt"
	"strings"

	"github.com/example/golang-rce-1/internal/app/model"
)

func ValidateDispatchRequest(taskType, outputFormat, videoCodec string) error {
	if !model.AllowedTaskTypes[taskType] {
		return fmt.Errorf("不支持的任务类型: %s，允许值: transcode, thumbnail, batch", taskType)
	}

	if outputFormat != "" {
		if !model.AllowedOutputFormats[strings.ToLower(outputFormat)] {
			return fmt.Errorf("不支持的输出格式: %s", outputFormat)
		}
	}

	if videoCodec != "" {
		if !model.AllowedVideoCodecs[strings.ToLower(videoCodec)] {
			return fmt.Errorf("不支持的视频编码器: %s", videoCodec)
		}
	}

	return nil
}

func ValidateThumbnailPreset(preset string) error {
	if _, ok := model.ThumbnailPresets[preset]; !ok {
		return fmt.Errorf("不支持的缩略图预设: %s，允许值: small, medium, large, hd", preset)
	}
	return nil
}

func ValidatePriority(priority int) int {
	if priority < 1 {
		return 1
	}
	if priority > 10 {
		return 10
	}
	return priority
}
