package util

import (
	"fmt"
	"path/filepath"

	"github.com/example/golang-rce-1/internal/app/model"
)

const FFprobeBin = "/usr/bin/ffprobe"

func BuildThumbnailCommand(sourcePath, outputPath, preset string, timeOffset int) ([]string, error) {
	dims, ok := model.ThumbnailPresets[preset]
	if !ok {
		dims = model.ThumbnailPresets[model.DefaultThumbnailPreset]
	}
	width := dims[0]
	height := dims[1]

	if timeOffset < 0 {
		timeOffset = 0
	}
	if timeOffset > 3600 {
		timeOffset = 3600
	}

	scaleFilter := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease", width, height)

	cmd := []string{
		FFmpegBin, "-y",
		"-ss", fmt.Sprintf("%d", timeOffset),
		"-i", sourcePath,
		"-vframes", "1",
		"-vf", scaleFilter,
		outputPath,
	}
	return cmd, nil
}

func BuildThumbnailOutputPath(baseDir, taskIDStr, preset string) string {
	return filepath.Join(baseDir, fmt.Sprintf("thumb_%s_%s.jpg", taskIDStr, preset))
}

func GetThumbnailDimensions(preset string) (int, int) {
	dims, ok := model.ThumbnailPresets[preset]
	if !ok {
		dims = model.ThumbnailPresets[model.DefaultThumbnailPreset]
	}
	return dims[0], dims[1]
}
